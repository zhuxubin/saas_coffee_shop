package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

var testLoc = time.FixedZone("Asia/Shanghai", 8*3600)

type slotItem struct {
	StartAt string `json:"start_at"`
	EndAt   string `json:"end_at"`
	Label   string `json:"label"`
}

type slotsData struct {
	Date                string     `json:"date"`
	BusinessDate        string     `json:"business_date"`
	Mode                string     `json:"mode"`
	IsOpenNow           bool       `json:"is_open_now"`
	AsapAvailable       bool       `json:"asap_available"`
	AsapExpectedStartAt string     `json:"asap_expected_start_at"`
	Slots               []slotItem `json:"slots"`
}

func fetchSlots(t *testing.T, storeID uint64, date, mode string) (int, envelope, slotsData) {
	t.Helper()
	path := fmt.Sprintf("/api/customer/v1/stores/%d/slots?date=%s&mode=%s", storeID, date, mode)
	status, env := requestJSON(t, http.MethodGet, path, "", nil)
	var data slotsData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode slots: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

type expectedSlot struct {
	startAt string
	endAt   string
	label   string
}

func testClock(minutes int) string {
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

func parseTestClock(clock string) int {
	var h, m int
	_, _ = fmt.Sscanf(clock, "%d:%d", &h, &m)
	return h*60 + m
}

func ceil30Test(minutes int) int {
	return ((minutes + 29) / 30) * 30
}

func expectedSlots(open, close string, now time.Time, date, mode string) ([]expectedSlot, bool, bool, string, string) {
	openMin, closeMin := parseTestClock(open), parseTestClock(close)
	nowMin := now.Hour()*60 + now.Minute()
	isOpenNow := nowMin >= openMin && nowMin < closeMin

	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, testLoc)
	if date == "tomorrow" {
		day = day.AddDate(0, 0, 1)
	}
	businessDate := day.Format("2006-01-02")

	slots := make([]expectedSlot, 0)
	asapAvailable := false
	asapAt := ""
	if date == "today" {
		if mode == "pickup" && isOpenNow && nowMin+15 <= closeMin {
			asapAvailable = true
			asapAt = now.Truncate(time.Minute).Add(15 * time.Minute).Format("2006-01-02 15:04:05")
		}
		if !isOpenNow {
			return slots, isOpenNow, asapAvailable, asapAt, businessDate
		}
	}

	startMin := ceil30Test(openMin) + 30
	if date == "today" {
		if nowStart := ceil30Test(nowMin) + 30; nowStart > startMin {
			startMin = nowStart
		}
	}

	if mode == "pickup" {
		for m := startMin; m <= closeMin; m += 30 {
			point := day.Add(time.Duration(m) * time.Minute)
			text := point.Format("2006-01-02 15:04:05")
			slots = append(slots, expectedSlot{startAt: text, endAt: text, label: point.Format("15:04")})
		}
		return slots, isOpenNow, asapAvailable, asapAt, businessDate
	}
	for m := startMin; m+30 <= closeMin; m += 30 {
		start := day.Add(time.Duration(m) * time.Minute)
		end := start.Add(30 * time.Minute)
		slots = append(slots, expectedSlot{
			startAt: start.Format("2006-01-02 15:04:05"),
			endAt:   end.Format("2006-01-02 15:04:05"),
			label:   start.Format("15:04") + "–" + end.Format("15:04"),
		})
	}
	return slots, isOpenNow, asapAvailable, asapAt, businessDate
}

func slotsMatch(actual slotsData, open, close string, now time.Time, date, mode string) bool {
	want, isOpen, asap, asapAt, businessDate := expectedSlots(open, close, now, date, mode)
	if actual.Date != date || actual.Mode != mode || actual.BusinessDate != businessDate ||
		actual.IsOpenNow != isOpen || actual.AsapAvailable != asap || actual.AsapExpectedStartAt != asapAt {
		return false
	}
	if len(actual.Slots) != len(want) {
		return false
	}
	for i := range want {
		if actual.Slots[i].StartAt != want[i].startAt || actual.Slots[i].EndAt != want[i].endAt ||
			actual.Slots[i].Label != want[i].label {
			return false
		}
	}
	return true
}

func assertSlotsFormula(t *testing.T, actual slotsData, open, close, date, mode string, nows ...time.Time) {
	t.Helper()
	for _, now := range nows {
		if slotsMatch(actual, open, close, now, date, mode) {
			return
		}
	}
	want, isOpen, asap, asapAt, businessDate := expectedSlots(open, close, nows[len(nows)-1], date, mode)
	t.Fatalf("slots mismatch for %s/%s open=%s close=%s\nactual=%+v\nwant=%+v isOpen=%v asap=%v at=%s date=%s",
		date, mode, open, close, actual, want, isOpen, asap, asapAt, businessDate)
}

func TestSlotsGeneration(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)
	now := time.Now().In(testLoc)
	nowMin := now.Hour()*60 + now.Minute()

	payloadA := sampleMerchantPayload("slots_owner_a")
	payloadA.Name, payloadA.StoreName, payloadA.StoreAddress = "拾光咖啡", "静安寺店", "愚园路 168 号 1 层"
	payloadA.OpenTime, payloadA.CloseTime = "00:00", "23:59"
	payloadA.DeliveryFeeCents = 500
	merchantA := createApprovedMerchant(t, adminToken, payloadA)

	t.Run("pickup today matches opening hours and current time", func(t *testing.T) {
		before := time.Now().In(testLoc)
		status, env, data := fetchSlots(t, merchantA.StoreID, "today", "pickup")
		after := time.Now().In(testLoc)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("pickup today slots failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		assertSlotsFormula(t, data, "00:00", "23:59", "today", "pickup", before, after)
		for _, slot := range data.Slots {
			if slot.StartAt != slot.EndAt {
				t.Fatalf("pickup slot should be a single time point: %+v", slot)
			}
		}
		if data.AsapAvailable {
			if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:00$`).MatchString(data.AsapExpectedStartAt) {
				t.Fatalf("unexpected asap expected time: %s", data.AsapExpectedStartAt)
			}
		}
	})

	t.Run("delivery today returns 30 minute windows when open", func(t *testing.T) {
		before := time.Now().In(testLoc)
		status, env, data := fetchSlots(t, merchantA.StoreID, "today", "delivery")
		after := time.Now().In(testLoc)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("delivery today slots failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		assertSlotsFormula(t, data, "00:00", "23:59", "today", "delivery", before, after)
		if data.AsapAvailable || data.AsapExpectedStartAt != "" {
			t.Fatalf("delivery should never offer asap: %+v", data)
		}
		for _, slot := range data.Slots {
			start, err := time.ParseInLocation("2006-01-02 15:04:05", slot.StartAt, testLoc)
			if err != nil {
				t.Fatalf("parse slot start: %v", err)
			}
			end, err := time.ParseInLocation("2006-01-02 15:04:05", slot.EndAt, testLoc)
			if err != nil {
				t.Fatalf("parse slot end: %v", err)
			}
			if end.Sub(start) != 30*time.Minute {
				t.Fatalf("delivery slot should span 30 minutes: %+v", slot)
			}
		}
	})

	t.Run("tomorrow pickup and delivery use opening buffer", func(t *testing.T) {
		status, env, pickup := fetchSlots(t, merchantA.StoreID, "tomorrow", "pickup")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("pickup tomorrow failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		tomorrow := time.Now().In(testLoc).AddDate(0, 0, 1).Format("2006-01-02")
		if pickup.BusinessDate != tomorrow || pickup.AsapAvailable || pickup.AsapExpectedStartAt != "" {
			t.Fatalf("unexpected tomorrow pickup meta: %+v", pickup)
		}
		if len(pickup.Slots) == 0 {
			t.Fatalf("tomorrow pickup should have slots: %+v", pickup)
		}
		if pickup.Slots[0].StartAt != tomorrow+" 00:30:00" || pickup.Slots[0].Label != "00:30" {
			t.Fatalf("tomorrow pickup should start at 00:30 after 30m buffer, got %+v", pickup.Slots[0])
		}
		if last := pickup.Slots[len(pickup.Slots)-1]; last.StartAt != tomorrow+" 23:30:00" {
			t.Fatalf("unexpected last tomorrow pickup slot: %+v", last)
		}

		status, env, delivery := fetchSlots(t, merchantA.StoreID, "tomorrow", "delivery")
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("delivery tomorrow failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if len(delivery.Slots) == 0 {
			t.Fatalf("tomorrow delivery should have slots: %+v", delivery)
		}
		if delivery.Slots[0].StartAt != tomorrow+" 00:30:00" || delivery.Slots[0].EndAt != tomorrow+" 01:00:00" {
			t.Fatalf("unexpected first tomorrow delivery slot: %+v", delivery.Slots[0])
		}
		if last := delivery.Slots[len(delivery.Slots)-1]; last.StartAt != tomorrow+" 23:00:00" || last.EndAt != tomorrow+" 23:30:00" {
			t.Fatalf("unexpected last tomorrow delivery slot: %+v", last)
		}
	})

	t.Run("tomorrow slots round opening time up to 30 minutes", func(t *testing.T) {
		payload := sampleMerchantPayload("slots_owner_b")
		payload.Name, payload.StoreName, payload.StoreAddress = "山野制所", "愚园路店", "愚园路 518 号"
		payload.OpenTime, payload.CloseTime = "08:10", "10:00"
		merchantB := createApprovedMerchant(t, adminToken, payload)
		tomorrow := time.Now().In(testLoc).AddDate(0, 0, 1).Format("2006-01-02")

		_, _, pickup := fetchSlots(t, merchantB.StoreID, "tomorrow", "pickup")
		gotPickup := make([]string, 0, len(pickup.Slots))
		for _, slot := range pickup.Slots {
			gotPickup = append(gotPickup, strings.TrimPrefix(slot.StartAt, tomorrow+" "))
		}
		wantPickup := []string{"09:00:00", "09:30:00", "10:00:00"}
		if strings.Join(gotPickup, ",") != strings.Join(wantPickup, ",") {
			t.Fatalf("want pickup slots %v, got %v", wantPickup, gotPickup)
		}

		_, _, delivery := fetchSlots(t, merchantB.StoreID, "tomorrow", "delivery")
		if len(delivery.Slots) != 2 ||
			delivery.Slots[0].StartAt != tomorrow+" 09:00:00" || delivery.Slots[0].EndAt != tomorrow+" 09:30:00" ||
			delivery.Slots[1].StartAt != tomorrow+" 09:30:00" || delivery.Slots[1].EndAt != tomorrow+" 10:00:00" {
			t.Fatalf("unexpected delivery slots for 08:10-10:00: %+v", delivery.Slots)
		}
	})

	t.Run("non business hours return no today slots and no asap", func(t *testing.T) {
		open, close := "00:00", "01:00"
		if nowMin < 60 {
			open, close = "02:00", "04:00"
		}
		payload := sampleMerchantPayload("slots_owner_closed")
		payload.Name, payload.StoreName, payload.StoreAddress = "白昼咖啡", "安福路店", "安福路 96 号"
		payload.OpenTime, payload.CloseTime = open, close
		merchantClosed := createApprovedMerchant(t, adminToken, payload)

		for _, mode := range []string{"pickup", "delivery"} {
			status, env, data := fetchSlots(t, merchantClosed.StoreID, "today", mode)
			if status != http.StatusOK || env.Code != 0 {
				t.Fatalf("closed today %s failed: %d/%d (%s)", mode, status, env.Code, env.Message)
			}
			if data.IsOpenNow || data.AsapAvailable || data.AsapExpectedStartAt != "" || len(data.Slots) != 0 {
				t.Fatalf("closed store today %s should have no slots/asap: %+v", mode, data)
			}
		}

		tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")
		_, _, pickup := fetchSlots(t, merchantClosed.StoreID, "tomorrow", "pickup")
		if len(pickup.Slots) == 0 {
			t.Fatalf("closed store should still allow tomorrow pickup")
		}
		firstStart := parseTestClock(open) + 30
		if open == "00:00" {
			firstStart = 30
		}
		if pickup.Slots[0].StartAt != fmt.Sprintf("%s %02d:%02d:00", tomorrow, firstStart/60, firstStart%60) {
			t.Fatalf("unexpected tomorrow first slot %+v for open %s", pickup.Slots[0], open)
		}
		if last := pickup.Slots[len(pickup.Slots)-1]; last.StartAt != tomorrow+" "+close+":00" {
			t.Fatalf("unexpected last tomorrow slot %+v for close %s", last, close)
		}
	})

	t.Run("asap unavailable when fewer than 15 minutes remain", func(t *testing.T) {
		closeMin := nowMin + 10
		if closeMin < 60 || closeMin > 23*60+59 {
			t.Skip("current time near midnight cannot build a valid closing window")
		}
		payload := sampleMerchantPayload("slots_owner_closing")
		payload.Name, payload.StoreName, payload.StoreAddress = "浅焙日记", "长乐路店", "长乐路 88 号"
		payload.OpenTime, payload.CloseTime = "00:00", testClock(closeMin)
		merchantClosing := createApprovedMerchant(t, adminToken, payload)

		before := time.Now().In(testLoc)
		status, env, data := fetchSlots(t, merchantClosing.StoreID, "today", "pickup")
		after := time.Now().In(testLoc)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("closing store slots failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		assertSlotsFormula(t, data, "00:00", testClock(closeMin), "today", "pickup", before, after)
		if data.AsapAvailable {
			t.Fatalf("asap should be unavailable when now+15 > close: %+v", data)
		}
	})

	t.Run("invalid params and inactive stores", func(t *testing.T) {
		if status, env := requestJSON(t, http.MethodGet,
			fmt.Sprintf("/api/customer/v1/stores/%d/slots?date=week&mode=pickup", merchantA.StoreID), "", nil); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid date want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodGet,
			fmt.Sprintf("/api/customer/v1/stores/%d/slots?date=today&mode=car", merchantA.StoreID), "", nil); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid mode want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env, _ := fetchSlots(t, 999999, "today", "pickup"); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown store slots want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}

		pendingPayload := sampleMerchantPayload("slots_owner_pending")
		pendingMerchant := createMerchant(t, adminToken, pendingPayload)
		if status, env, _ := fetchSlots(t, pendingMerchant.StoreID, "today", "pickup"); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("pending store slots want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		disabledPayload := sampleMerchantPayload("slots_owner_disabled")
		disabledMerchant := createApprovedMerchant(t, adminToken, disabledPayload)
		mustMerchantAction(t, adminToken, disabledMerchant.ID, "disable", "disabled")
		if status, env, _ := fetchSlots(t, disabledMerchant.StoreID, "tomorrow", "delivery"); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("disabled store slots want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})
}

type addressData struct {
	ID            uint64 `json:"id"`
	ContactName   string `json:"contact_name"`
	ContactPhone  string `json:"contact_phone"`
	DetailAddress string `json:"detail_address"`
	IsDefault     bool   `json:"is_default"`
}

type addressListData struct {
	List  []addressData `json:"list"`
	Total int           `json:"total"`
}

func createAddress(t *testing.T, token, name, phone, detail string, isDefault bool) (int, envelope) {
	t.Helper()
	return requestJSON(t, http.MethodPost, "/api/customer/v1/addresses", token, map[string]any{
		"contact_name":   name,
		"contact_phone":  phone,
		"detail_address": detail,
		"is_default":     isDefault,
	})
}

func decodeAddress(t *testing.T, env envelope) addressData {
	t.Helper()
	var data addressData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode address: %v\ndata=%s", err, string(env.Data))
	}
	return data
}

func listAddresses(t *testing.T, token string) (int, envelope, addressListData) {
	t.Helper()
	status, env := requestJSON(t, http.MethodGet, "/api/customer/v1/addresses", token, nil)
	var data addressListData
	if status == http.StatusOK {
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("decode addresses: %v\ndata=%s", err, string(env.Data))
		}
	}
	return status, env, data
}

func TestCustomerAddresses(t *testing.T) {
	resetData(t)
	token, _ := loginTestCustomer(t, uniquePhone())
	otherToken, _ := loginTestCustomer(t, uniquePhone())

	t.Run("address endpoints require login", func(t *testing.T) {
		if status, env, _ := listAddresses(t, ""); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous list want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := createAddress(t, "", "林屿", "13800001111", "愚园路 168 号", false); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous create want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	status, env, list := listAddresses(t, token)
	if status != http.StatusOK || env.Code != 0 || list.Total != 0 || len(list.List) != 0 {
		t.Fatalf("want empty address list, got %d/%d %+v", status, env.Code, list)
	}

	var addr1, addr2, addr3 addressData
	t.Run("first address becomes default automatically", func(t *testing.T) {
		status, env := createAddress(t, token, "林屿", "13800001111", "愚园路 168 号 1 层", false)
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create first address failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		addr1 = decodeAddress(t, env)
		if addr1.ID == 0 || addr1.ContactName != "林屿" || addr1.ContactPhone != "13800001111" ||
			addr1.DetailAddress != "愚园路 168 号 1 层" || !addr1.IsDefault {
			t.Fatalf("first address should be default: %+v", addr1)
		}
	})

	t.Run("create more addresses and switch default", func(t *testing.T) {
		status, env := createAddress(t, token, "方晓", "13800002222", "愚园路 518 号", false)
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create second address failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		addr2 = decodeAddress(t, env)
		if addr2.IsDefault {
			t.Fatalf("second address should not be default: %+v", addr2)
		}

		status, env = createAddress(t, token, "陈嘉", "13800003333", "安福路 96 号", true)
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create default address failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		addr3 = decodeAddress(t, env)
		if !addr3.IsDefault {
			t.Fatalf("explicit default address should be default: %+v", addr3)
		}

		_, _, list := listAddresses(t, token)
		if list.Total != 3 || len(list.List) != 3 || list.List[0].ID != addr3.ID || !list.List[0].IsDefault {
			t.Fatalf("default address should be listed first: %+v", list.List)
		}
		defaultCount := 0
		for _, item := range list.List {
			if item.IsDefault {
				defaultCount++
			}
		}
		if defaultCount != 1 {
			t.Fatalf("should only have one default address, got %d", defaultCount)
		}

		status, env = requestJSON(t, http.MethodPut, fmt.Sprintf("/api/customer/v1/addresses/%d/default", addr2.ID), token, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("set default failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if changed := decodeAddress(t, env); !changed.IsDefault || changed.ID != addr2.ID {
			t.Fatalf("set default returned unexpected address: %+v", changed)
		}
		_, _, list = listAddresses(t, token)
		if list.List[0].ID != addr2.ID || !list.List[0].IsDefault {
			t.Fatalf("new default should be first: %+v", list.List)
		}
		for _, item := range list.List {
			if item.ID == addr3.ID && item.IsDefault {
				t.Fatalf("old default should be cleared")
			}
		}
	})

	t.Run("update address and keep or change default", func(t *testing.T) {
		status, env := requestJSON(t, http.MethodPut, fmt.Sprintf("/api/customer/v1/addresses/%d", addr2.ID), token, map[string]any{
			"contact_name":   "方晓改",
			"contact_phone":  "13800009999",
			"detail_address": "愚园路 518 号 2 层",
			"is_default":     false,
		})
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("update address failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		updated := decodeAddress(t, env)
		if updated.ContactName != "方晓改" || updated.ContactPhone != "13800009999" ||
			updated.DetailAddress != "愚园路 518 号 2 层" || !updated.IsDefault {
			t.Fatalf("updating default address without flag should keep default: %+v", updated)
		}

		status, env = requestJSON(t, http.MethodPut, fmt.Sprintf("/api/customer/v1/addresses/%d", addr1.ID), token, map[string]any{
			"contact_name":   "林屿",
			"contact_phone":  "13800001111",
			"detail_address": "愚园路 168 号 1 层 A 室",
			"is_default":     true,
		})
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("update to default failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if updated := decodeAddress(t, env); !updated.IsDefault || updated.DetailAddress != "愚园路 168 号 1 层 A 室" {
			t.Fatalf("unexpected default update result: %+v", updated)
		}
		_, _, list := listAddresses(t, token)
		if list.List[0].ID != addr1.ID || !list.List[0].IsDefault {
			t.Fatalf("address 1 should be default first: %+v", list.List)
		}
	})

	t.Run("validation and ownership errors", func(t *testing.T) {
		invalidPayloads := []map[string]any{
			{"contact_name": " ", "contact_phone": "13800001111", "detail_address": "愚园路 1 号"},
			{"contact_name": "林屿", "contact_phone": "123", "detail_address": "愚园路 1 号"},
			{"contact_name": "林屿", "contact_phone": "13800001111", "detail_address": " "},
		}
		for _, payload := range invalidPayloads {
			status, env := requestJSON(t, http.MethodPost, "/api/customer/v1/addresses", token, payload)
			if status != http.StatusBadRequest || env.Code != 40000 {
				t.Fatalf("invalid address %+v want 400/40000, got %d/%d (%s)", payload, status, env.Code, env.Message)
			}
		}

		if status, env := requestJSON(t, http.MethodPut, "/api/customer/v1/addresses/999999", token, map[string]any{
			"contact_name": "林屿", "contact_phone": "13800001111", "detail_address": "愚园路 1 号",
		}); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown address update want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodDelete, "/api/customer/v1/addresses/999999", token, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("unknown address delete want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPut, "/api/customer/v1/addresses/abc/default", token, nil); status != http.StatusBadRequest || env.Code != 40000 {
			t.Fatalf("invalid address id want 400/40000, got %d/%d (%s)", status, env.Code, env.Message)
		}

		// 其他顾客不能读取、修改或删除
		if status, env, otherList := listAddresses(t, otherToken); status != http.StatusOK || env.Code != 0 || otherList.Total != 0 {
			t.Fatalf("other customer should see no addresses: %+v", otherList)
		}
		if status, env := requestJSON(t, http.MethodPut, fmt.Sprintf("/api/customer/v1/addresses/%d", addr1.ID), otherToken, map[string]any{
			"contact_name": "越权", "contact_phone": "13800001111", "detail_address": "越权地址",
		}); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("cross-customer update want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodDelete, fmt.Sprintf("/api/customer/v1/addresses/%d", addr1.ID), otherToken, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("cross-customer delete want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPut, fmt.Sprintf("/api/customer/v1/addresses/%d/default", addr1.ID), otherToken, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("cross-customer default want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("deleting default promotes another address", func(t *testing.T) {
		// 当前默认是 addr1，剩余顺序按 id：addr2、addr3
		if status, env := requestJSON(t, http.MethodDelete, fmt.Sprintf("/api/customer/v1/addresses/%d", addr1.ID), token, nil); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("delete default failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		_, _, list := listAddresses(t, token)
		if list.Total != 2 || list.List[0].ID != addr2.ID || !list.List[0].IsDefault {
			t.Fatalf("deleting default should promote earliest remaining address: %+v", list.List)
		}
		if status, env := requestJSON(t, http.MethodDelete, fmt.Sprintf("/api/customer/v1/addresses/%d", addr3.ID), token, nil); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("delete non-default failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		_, _, list = listAddresses(t, token)
		if list.Total != 1 || list.List[0].ID != addr2.ID || !list.List[0].IsDefault {
			t.Fatalf("unexpected remaining addresses: %+v", list.List)
		}
	})
}

type orderItemData struct {
	ProductID       uint64 `json:"product_id"`
	ProductName     string `json:"product_name"`
	ImageURL        string `json:"image_url"`
	SpecText        string `json:"spec_text"`
	UnitPriceCents  int64  `json:"unit_price_cents"`
	Qty             int    `json:"qty"`
	LineAmountCents int64  `json:"line_amount_cents"`
}

type orderData struct {
	ID               uint64          `json:"id"`
	OrderNo          string          `json:"order_no"`
	Status           string          `json:"status"`
	FulfillmentMode  string          `json:"fulfillment_mode"`
	TimeMode         string          `json:"time_mode"`
	ExpectedStartAt  string          `json:"expected_start_at"`
	ExpectedEndAt    string          `json:"expected_end_at"`
	PickupCode       string          `json:"pickup_code"`
	BusinessDate     string          `json:"business_date"`
	MerchantID       uint64          `json:"merchant_id"`
	MerchantName     string          `json:"merchant_name"`
	StoreID          uint64          `json:"store_id"`
	StoreName        string          `json:"store_name"`
	StoreAddress     string          `json:"store_address"`
	ContactName      string          `json:"contact_name"`
	ContactPhone     string          `json:"contact_phone"`
	AddressDetail    string          `json:"address_detail"`
	Note             string          `json:"note"`
	ItemsAmountCents int64           `json:"items_amount_cents"`
	DeliveryFeeCents int64           `json:"delivery_fee_cents"`
	TotalAmountCents int64           `json:"total_amount_cents"`
	CreatedAt        string          `json:"created_at"`
	Items            []orderItemData `json:"items"`
}

func decodeOrder(t *testing.T, env envelope) orderData {
	t.Helper()
	var data orderData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode order: %v\ndata=%s", err, string(env.Data))
	}
	return data
}

func optionIDMap(t *testing.T, productID uint64) map[string]uint64 {
	t.Helper()
	_, _, detail := fetchProductDetail(t, productID)
	ids := make(map[string]uint64)
	for _, group := range detail.SpecGroups {
		for _, option := range group.Options {
			ids[option.Name] = option.ID
		}
	}
	return ids
}

func createOrder(t *testing.T, token string, payload map[string]any) (int, envelope) {
	t.Helper()
	return requestJSON(t, http.MethodPost, "/api/customer/v1/orders", token, payload)
}

// validPickupTiming 返回当前可用的自取时间参数：营业时间内优先尽快取餐，临近午夜时退回明日首个预约时点。
func validPickupTiming(t *testing.T, storeID uint64) (timeMode, startAt, endAt string) {
	t.Helper()
	now := time.Now().In(testLoc)
	nowMin := now.Hour()*60 + now.Minute()
	if nowMin+15 <= 23*60+59 {
		return "asap", "", ""
	}
	_, _, slots := fetchSlots(t, storeID, "tomorrow", "pickup")
	if len(slots.Slots) == 0 {
		t.Fatalf("no available pickup slots for fallback")
	}
	return "reserved", slots.Slots[0].StartAt, slots.Slots[0].EndAt
}

func applyPickupTiming(payload map[string]any, timeMode, startAt, endAt string) {
	payload["time_mode"] = timeMode
	if timeMode == "reserved" {
		payload["expected_start_at"] = startAt
		payload["expected_end_at"] = endAt
	}
}

func TestOrderCreationAndValidation(t *testing.T) {
	resetData(t)
	adminToken := loginPlatformAdmin(t)
	now := time.Now().In(testLoc)
	nowMin := now.Hour()*60 + now.Minute()

	payloadA := sampleMerchantPayload("order_owner_a")
	payloadA.Name, payloadA.ContactName, payloadA.StoreName, payloadA.StoreAddress = "拾光咖啡", "林屿", "静安寺店", "愚园路 168 号 1 层 A 室"
	payloadA.OpenTime, payloadA.CloseTime = "00:00", "23:59"
	payloadA.DeliveryFeeCents = 400
	merchantA := createApprovedMerchant(t, adminToken, payloadA)
	tokenA := loginMerchant(t, "order_owner_a", "secret123")
	_, _, cats := listCategories(t, tokenA)
	catLatte, catAmericano := cats.List[0].ID, cats.List[1].ID

	createProduct := func(name, flavor string, categoryID uint64, price int64, temp string) productItem {
		status, env := requestJSON(t, http.MethodPost, "/api/merchant/v1/products", tokenA,
			productPayload(name, flavor, categoryID, price, temp))
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create %s failed: %d/%d (%s)", name, status, env.Code, env.Message)
		}
		return decodeProduct(t, env)
	}
	hotLatte := createProduct("燕麦拿铁", "燕麦奶 · 双份浓缩", catLatte, 2800, "hot")
	coldAmericano := createProduct("柚香冰美式", "西柚 · 中浅烘焙", catAmericano, 2400, "cold")
	hotOpts := optionIDMap(t, hotLatte.ID)
	coldOpts := optionIDMap(t, coldAmericano.ID)

	customerToken, customerID := loginTestCustomer(t, uniquePhone())
	otherToken, _ := loginTestCustomer(t, uniquePhone())

	status, env := createAddress(t, customerToken, "林屿", "13800001111", "愚园路 168 号 1 层", true)
	if status != http.StatusCreated || env.Code != 0 {
		t.Fatalf("create customer address failed: %d/%d (%s)", status, env.Code, env.Message)
	}
	addr1 := decodeAddress(t, env)

	pickupItem := func(qty int) map[string]any {
		return map[string]any{
			"product_id":      hotLatte.ID,
			"spec_option_ids": []uint64{hotOpts["中杯"], hotOpts["热"], hotOpts["加一份浓缩"]},
			"qty":             qty,
		}
	}

	t.Run("pickup asap order recalculates price and snapshots rows", func(t *testing.T) {
		if nowMin+15 > 23*60+59 {
			t.Skip("current time is within 15 minutes of midnight")
		}
		before := time.Now().In(testLoc)
		status, env := createOrder(t, customerToken, map[string]any{
			"store_id":                    merchantA.StoreID,
			"fulfillment_mode":            "pickup",
			"time_mode":                   "asap",
			"note":                        "少糖",
			"expected_total_amount_cents": 6400,
			"items":                       []map[string]any{pickupItem(2)},
		})
		after := time.Now().In(testLoc)
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create pickup asap order failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		order := decodeOrder(t, env)

		dayKey := before.Format("20060102")
		if order.OrderNo == "" || len(order.OrderNo) != 14 || order.OrderNo[:8] != dayKey {
			if order.OrderNo == "" || len(order.OrderNo) != 14 || (order.OrderNo[:8] != dayKey && order.OrderNo[:8] != after.Format("20060102")) {
				t.Fatalf("unexpected order_no: %q", order.OrderNo)
			}
		}
		if !regexp.MustCompile(`^A\d{3,}$`).MatchString(order.PickupCode) {
			t.Fatalf("pickup code should start with A: %q", order.PickupCode)
		}
		if order.Status != "pending_accept" || order.FulfillmentMode != "pickup" || order.TimeMode != "asap" {
			t.Fatalf("unexpected order meta: %+v", order)
		}
		if order.ExpectedStartAt != order.ExpectedEndAt {
			t.Fatalf("asap start/end should equal: %+v", order)
		}
		startOK := order.ExpectedStartAt == before.Truncate(time.Minute).Add(15*time.Minute).Format("2006-01-02 15:04:05") ||
			order.ExpectedStartAt == after.Truncate(time.Minute).Add(15*time.Minute).Format("2006-01-02 15:04:05")
		if !startOK {
			t.Fatalf("unexpected asap expected time: %s", order.ExpectedStartAt)
		}
		if order.ItemsAmountCents != 6400 || order.DeliveryFeeCents != 0 || order.TotalAmountCents != 6400 {
			t.Fatalf("unexpected amounts: %+v", order)
		}
		if order.MerchantID != merchantA.ID || order.MerchantName != "拾光咖啡" || order.StoreID != merchantA.StoreID ||
			order.StoreName != "静安寺店" || order.StoreAddress != "愚园路 168 号 1 层 A 室" {
			t.Fatalf("unexpected store snapshot in order: %+v", order)
		}
		if order.ContactName != "" || order.ContactPhone != "" || order.AddressDetail != "" {
			t.Fatalf("pickup order should not keep delivery address: %+v", order)
		}
		if order.Note != "少糖" || len(order.Items) != 1 {
			t.Fatalf("unexpected note/items: %+v", order)
		}
		item := order.Items[0]
		if item.ProductID != hotLatte.ID || item.ProductName != "燕麦拿铁" ||
			item.SpecText != "中杯 · 热 · 加一份浓缩" || item.UnitPriceCents != 3200 ||
			item.Qty != 2 || item.LineAmountCents != 6400 {
			t.Fatalf("unexpected order item snapshot: %+v", item)
		}
		if order.CreatedAt == "" {
			t.Fatalf("created_at should be present")
		}

		var rowMerchantID, rowStoreID, rowCustomerID uint64
		var rowStatus, rowPickupCode, rowPayStatus, rowBusinessDate string
		if err := testDB.QueryRow(
			`SELECT merchant_id, store_id, customer_id, status, pickup_code, pay_status, DATE_FORMAT(business_date, '%Y-%m-%d')
			 FROM orders WHERE id = ?`, order.ID).
			Scan(&rowMerchantID, &rowStoreID, &rowCustomerID, &rowStatus, &rowPickupCode, &rowPayStatus, &rowBusinessDate); err != nil {
			t.Fatalf("query order row: %v", err)
		}
		if rowMerchantID != merchantA.ID || rowStoreID != merchantA.StoreID || rowCustomerID != customerID ||
			rowStatus != "pending_accept" || rowPickupCode != order.PickupCode || rowPayStatus != "unpaid" ||
			rowBusinessDate != now.Format("2006-01-02") {
			t.Fatalf("unexpected order row: merchant=%d store=%d customer=%d status=%s code=%s pay=%s date=%s",
				rowMerchantID, rowStoreID, rowCustomerID, rowStatus, rowPickupCode, rowPayStatus, rowBusinessDate)
		}

		var snapshotJSON sql.NullString
		if err := testDB.QueryRow(
			`SELECT options_snapshot FROM order_items WHERE order_id = ? AND product_id = ?`, order.ID, hotLatte.ID).
			Scan(&snapshotJSON); err != nil {
			t.Fatalf("query order item snapshot: %v", err)
		}
		var snapshots []struct {
			GroupName       string `json:"group_name"`
			GroupCode       string `json:"group_code"`
			OptionName      string `json:"option_name"`
			PriceDeltaCents int64  `json:"price_delta_cents"`
		}
		if !snapshotJSON.Valid || json.Unmarshal([]byte(snapshotJSON.String), &snapshots) != nil || len(snapshots) != 3 {
			t.Fatalf("unexpected options snapshot: %v", snapshotJSON.String)
		}
		if snapshots[0].OptionName != "中杯" || snapshots[1].OptionName != "热" ||
			snapshots[2].OptionName != "加一份浓缩" || snapshots[2].PriceDeltaCents != 400 {
			t.Fatalf("unexpected snapshot content: %+v", snapshots)
		}

		var fromStatus, toStatus, operatorType string
		var operatorID uint64
		if err := testDB.QueryRow(
			`SELECT from_status, to_status, operator_type, operator_id FROM order_status_logs WHERE order_id = ? ORDER BY id LIMIT 1`,
			order.ID).Scan(&fromStatus, &toStatus, &operatorType, &operatorID); err != nil {
			t.Fatalf("query status log: %v", err)
		}
		if fromStatus != "" || toStatus != "pending_accept" || operatorType != "customer" || operatorID != customerID {
			t.Fatalf("unexpected initial status log: %s->%s %s %d", fromStatus, toStatus, operatorType, operatorID)
		}

		// 顾客可读取自己的订单，其他顾客与游客不可读取
		status, env = requestJSON(t, http.MethodGet, fmt.Sprintf("/api/customer/v1/orders/%d", order.ID), customerToken, nil)
		if status != http.StatusOK || env.Code != 0 {
			t.Fatalf("get own order failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if fetched := decodeOrder(t, env); fetched.OrderNo != order.OrderNo || len(fetched.Items) != 1 {
			t.Fatalf("order detail mismatch: %+v", fetched)
		}
		if status, env = requestJSON(t, http.MethodGet, fmt.Sprintf("/api/customer/v1/orders/%d", order.ID), otherToken, nil); status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("other customer get order want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env = requestJSON(t, http.MethodGet, fmt.Sprintf("/api/customer/v1/orders/%d", order.ID), "", nil); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous get order want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("pickup reserved slot and delivery slot orders", func(t *testing.T) {
		var tomorrowPickupSlot, tomorrowDeliverySlot slotItem

		_, _, pickupSlots := fetchSlots(t, merchantA.StoreID, "tomorrow", "pickup")
		if len(pickupSlots.Slots) == 0 {
			t.Fatalf("tomorrow pickup slots empty")
		}
		tomorrowPickupSlot = pickupSlots.Slots[0]

		status, env := createOrder(t, customerToken, map[string]any{
			"store_id":                    merchantA.StoreID,
			"fulfillment_mode":            "pickup",
			"time_mode":                   "reserved",
			"expected_start_at":           tomorrowPickupSlot.StartAt,
			"expected_end_at":             tomorrowPickupSlot.EndAt,
			"expected_total_amount_cents": 2800,
			"items": []map[string]any{
				{"product_id": hotLatte.ID, "spec_option_ids": []uint64{hotOpts["中杯"], hotOpts["热"]}, "qty": 1},
			},
		})
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("pickup reserved order failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		pickupOrder := decodeOrder(t, env)
		if pickupOrder.TimeMode != "reserved" || pickupOrder.ExpectedStartAt != tomorrowPickupSlot.StartAt ||
			pickupOrder.ExpectedEndAt != tomorrowPickupSlot.EndAt || pickupOrder.PickupCode[0] != 'A' {
			t.Fatalf("unexpected pickup reserved order: %+v", pickupOrder)
		}
		if pickupOrder.TotalAmountCents != 2800 || pickupOrder.Items[0].UnitPriceCents != 2800 {
			t.Fatalf("unexpected pickup reserved amounts: %+v", pickupOrder)
		}

		_, _, deliverySlots := fetchSlots(t, merchantA.StoreID, "tomorrow", "delivery")
		if len(deliverySlots.Slots) == 0 {
			t.Fatalf("tomorrow delivery slots empty")
		}
		tomorrowDeliverySlot = deliverySlots.Slots[0]

		status, env = createOrder(t, customerToken, map[string]any{
			"store_id":                    merchantA.StoreID,
			"fulfillment_mode":            "delivery",
			"time_mode":                   "reserved",
			"expected_start_at":           tomorrowDeliverySlot.StartAt,
			"expected_end_at":             tomorrowDeliverySlot.EndAt,
			"address_id":                  addr1.ID,
			"expected_total_amount_cents": 2800,
			"items": []map[string]any{
				{"product_id": coldAmericano.ID, "spec_option_ids": []uint64{coldOpts["中杯"], coldOpts["正常冰"]}, "qty": 1},
			},
		})
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("delivery reserved order failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		deliveryOrder := decodeOrder(t, env)
		if deliveryOrder.FulfillmentMode != "delivery" || deliveryOrder.TimeMode != "reserved" ||
			deliveryOrder.ExpectedStartAt != tomorrowDeliverySlot.StartAt || deliveryOrder.ExpectedEndAt != tomorrowDeliverySlot.EndAt {
			t.Fatalf("unexpected delivery order time: %+v", deliveryOrder)
		}
		if deliveryOrder.PickupCode[0] != 'D' {
			t.Fatalf("delivery code should start with D: %q", deliveryOrder.PickupCode)
		}
		if deliveryOrder.ItemsAmountCents != 2400 || deliveryOrder.DeliveryFeeCents != 400 || deliveryOrder.TotalAmountCents != 2800 {
			t.Fatalf("unexpected delivery amounts: %+v", deliveryOrder)
		}
		if deliveryOrder.ContactName != "林屿" || deliveryOrder.ContactPhone != "13800001111" ||
			deliveryOrder.AddressDetail != "愚园路 168 号 1 层" {
			t.Fatalf("unexpected address snapshot: %+v", deliveryOrder)
		}
		if deliveryOrder.Items[0].SpecText != "中杯 · 正常冰" || deliveryOrder.Items[0].UnitPriceCents != 2400 {
			t.Fatalf("unexpected delivery item: %+v", deliveryOrder.Items[0])
		}

		// 第二笔配送订单取餐码与订单号递增
		status, env = createOrder(t, customerToken, map[string]any{
			"store_id":                    merchantA.StoreID,
			"fulfillment_mode":            "delivery",
			"time_mode":                   "reserved",
			"expected_start_at":           tomorrowDeliverySlot.StartAt,
			"expected_end_at":             tomorrowDeliverySlot.EndAt,
			"address_id":                  addr1.ID,
			"expected_total_amount_cents": 2800,
			"items": []map[string]any{
				{"product_id": coldAmericano.ID, "spec_option_ids": []uint64{coldOpts["中杯"], coldOpts["正常冰"]}, "qty": 1},
			},
		})
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("second delivery order failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		secondDelivery := decodeOrder(t, env)
		if secondDelivery.OrderNo == deliveryOrder.OrderNo || secondDelivery.PickupCode == deliveryOrder.PickupCode {
			t.Fatalf("second order should have new order no and pickup code: %+v %+v", deliveryOrder, secondDelivery)
		}
		firstNo, _ := strconv.ParseInt(deliveryOrder.OrderNo[8:], 10, 64)
		secondNo, _ := strconv.ParseInt(secondDelivery.OrderNo[8:], 10, 64)
		if secondNo != firstNo+1 {
			t.Fatalf("order number sequence should increment by 1: %d -> %d", firstNo, secondNo)
		}
		firstCode, _ := strconv.Atoi(deliveryOrder.PickupCode[1:])
		secondCode, _ := strconv.Atoi(secondDelivery.PickupCode[1:])
		if secondCode != firstCode+1 {
			t.Fatalf("delivery code sequence should increment by 1: %d -> %d", firstCode, secondCode)
		}
	})

	t.Run("order input and spec validation failures", func(t *testing.T) {
		if status, env := createOrder(t, "", map[string]any{
			"store_id": merchantA.StoreID, "fulfillment_mode": "pickup", "time_mode": "asap",
			"items": []map[string]any{pickupItem(1)},
		}); status != http.StatusUnauthorized || env.Code != 40100 {
			t.Fatalf("anonymous order want 401/40100, got %d/%d (%s)", status, env.Code, env.Message)
		}

		timingMode, timingStart, timingEnd := validPickupTiming(t, merchantA.StoreID)
		validBase := func() map[string]any {
			payload := map[string]any{
				"store_id":                    merchantA.StoreID,
				"fulfillment_mode":            "pickup",
				"expected_total_amount_cents": 3200,
				"items":                       []map[string]any{pickupItem(1)},
			}
			applyPickupTiming(payload, timingMode, timingStart, timingEnd)
			return payload
		}

		badPayloads := []struct {
			name   string
			mutate func(map[string]any)
		}{
			{"empty items", func(m map[string]any) { m["items"] = []map[string]any{} }},
			{"invalid fulfillment mode", func(m map[string]any) { m["fulfillment_mode"] = "drone" }},
			{"invalid time mode", func(m map[string]any) { m["time_mode"] = "later" }},
			{"delivery with asap", func(m map[string]any) {
				m["fulfillment_mode"] = "delivery"
				m["time_mode"] = "asap"
				m["address_id"] = addr1.ID
			}},
			{"qty zero", func(m map[string]any) { m["items"] = []map[string]any{pickupItem(0)} }},
			{"qty too large", func(m map[string]any) { m["items"] = []map[string]any{pickupItem(100)} }},
			{"missing store", func(m map[string]any) { m["store_id"] = 0 }},
			{"note too long", func(m map[string]any) { m["note"] = strings.Repeat("备注", 40) }},
			{"reserved bad time", func(m map[string]any) {
				m["time_mode"] = "reserved"
				m["expected_start_at"] = "not-a-time"
			}},
			{"delivery missing address", func(m map[string]any) {
				m["fulfillment_mode"] = "delivery"
				m["time_mode"] = "reserved"
				m["expected_start_at"] = time.Now().AddDate(0, 0, 1).Format("2006-01-02") + " 10:00:00"
				m["expected_end_at"] = time.Now().AddDate(0, 0, 1).Format("2006-01-02") + " 10:30:00"
			}},
			{"missing required cup size", func(m map[string]any) {
				m["items"] = []map[string]any{{"product_id": hotLatte.ID, "spec_option_ids": []uint64{hotOpts["热"]}, "qty": 1}}
			}},
			{"two single cup sizes", func(m map[string]any) {
				m["items"] = []map[string]any{{"product_id": hotLatte.ID, "spec_option_ids": []uint64{hotOpts["中杯"], hotOpts["大杯"], hotOpts["热"]}, "qty": 1}}
			}},
			{"unknown option", func(m map[string]any) {
				m["items"] = []map[string]any{{"product_id": hotLatte.ID, "spec_option_ids": []uint64{hotOpts["中杯"], hotOpts["热"], 999999}, "qty": 1}}
			}},
			{"duplicate option", func(m map[string]any) {
				m["items"] = []map[string]any{{"product_id": hotLatte.ID, "spec_option_ids": []uint64{hotOpts["中杯"], hotOpts["中杯"], hotOpts["热"]}, "qty": 1}}
			}},
			{"temperature mismatch", func(m map[string]any) {
				m["items"] = []map[string]any{{"product_id": hotLatte.ID, "spec_option_ids": []uint64{hotOpts["中杯"], coldOpts["正常冰"]}, "qty": 1}}
			}},
		}
		for _, tc := range badPayloads {
			t.Run(tc.name, func(t *testing.T) {
				payload := validBase()
				tc.mutate(payload)
				status, env := createOrder(t, customerToken, payload)
				if status != http.StatusBadRequest || env.Code != 40000 {
					t.Fatalf("%s want 400/40000, got %d/%d (%s)", tc.name, status, env.Code, env.Message)
				}
			})
		}

		// 其他顾客的地址不可用
		status, env := createAddress(t, otherToken, "方晓", "13800002222", "愚园路 518 号", true)
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("create other address failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		otherAddr := decodeAddress(t, env)
		_, _, deliverySlots := fetchSlots(t, merchantA.StoreID, "tomorrow", "delivery")
		slot := deliverySlots.Slots[0]
		status, env = createOrder(t, customerToken, map[string]any{
			"store_id": merchantA.StoreID, "fulfillment_mode": "delivery", "time_mode": "reserved",
			"expected_start_at": slot.StartAt, "expected_end_at": slot.EndAt,
			"address_id": otherAddr.ID,
			"items":      []map[string]any{{"product_id": coldAmericano.ID, "spec_option_ids": []uint64{coldOpts["中杯"], coldOpts["正常冰"]}, "qty": 1}},
		})
		if status != http.StatusNotFound || env.Code != 40400 {
			t.Fatalf("other customer's address want 404/40400, got %d/%d (%s)", status, env.Code, env.Message)
		}
	})

	t.Run("stale price, off shelf, invalid slot, closed store and disabled store", func(t *testing.T) {
		timingMode, timingStart, timingEnd := validPickupTiming(t, merchantA.StoreID)
		pickupPayload := func(expectedTotal int64, items []map[string]any) map[string]any {
			payload := map[string]any{
				"store_id":                    merchantA.StoreID,
				"fulfillment_mode":            "pickup",
				"expected_total_amount_cents": expectedTotal,
				"items":                       items,
			}
			applyPickupTiming(payload, timingMode, timingStart, timingEnd)
			return payload
		}

		// 价格不一致（与前端期望总价不符）
		status, env := createOrder(t, customerToken, pickupPayload(100, []map[string]any{pickupItem(1)}))
		if status != http.StatusConflict || env.Code != 40900 || !strings.Contains(env.Message, "刷新购物袋") {
			t.Fatalf("stale total want 409/40900 with refresh hint, got %d/%d (%s)", status, env.Code, env.Message)
		}

		// 商品下架
		if status, env := requestJSON(t, http.MethodPatch,
			fmt.Sprintf("/api/merchant/v1/products/%d/status", coldAmericano.ID), tokenA,
			map[string]string{"status": "off_shelf"}); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("off-shelf failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		coldItem := map[string]any{
			"product_id":      coldAmericano.ID,
			"spec_option_ids": []uint64{coldOpts["中杯"], coldOpts["正常冰"]},
			"qty":             1,
		}
		status, env = createOrder(t, customerToken, pickupPayload(2400, []map[string]any{coldItem}))
		if status != http.StatusConflict || env.Code != 40900 || !strings.Contains(env.Message, "下架") || !strings.Contains(env.Message, "刷新购物袋") {
			t.Fatalf("off-shelf product want 409 with refresh hint, got %d/%d (%s)", status, env.Code, env.Message)
		}
		if status, env := requestJSON(t, http.MethodPatch,
			fmt.Sprintf("/api/merchant/v1/products/%d/status", coldAmericano.ID), tokenA,
			map[string]string{"status": "on_sale"}); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("re-enable failed: %d/%d (%s)", status, env.Code, env.Message)
		}

		// 商品改价后用旧总价下单被拒，用新总价成功
		update := productPayload("燕麦拿铁", "燕麦奶 · 双份浓缩", catLatte, 3000, "hot")
		if status, env := requestJSON(t, http.MethodPut,
			fmt.Sprintf("/api/merchant/v1/products/%d", hotLatte.ID), tokenA, update); status != http.StatusOK || env.Code != 0 {
			t.Fatalf("update product price failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env = createOrder(t, customerToken, pickupPayload(3200, []map[string]any{pickupItem(1)}))
		if status != http.StatusConflict || env.Code != 40900 || !strings.Contains(env.Message, "刷新购物袋") {
			t.Fatalf("changed price want 409 with refresh hint, got %d/%d (%s)", status, env.Code, env.Message)
		}
		status, env = createOrder(t, customerToken, pickupPayload(3400, []map[string]any{pickupItem(1)}))
		if status != http.StatusCreated || env.Code != 0 {
			t.Fatalf("order with updated price failed: %d/%d (%s)", status, env.Code, env.Message)
		}
		if repriced := decodeOrder(t, env); repriced.TotalAmountCents != 3400 || repriced.Items[0].UnitPriceCents != 3400 {
			t.Fatalf("server should recompute new price 3400: %+v", repriced)
		}

		// 时段失效：历史日期、非 30 分钟对齐、配送结束时间不匹配
		status, env = createOrder(t, customerToken, map[string]any{
			"store_id": merchantA.StoreID, "fulfillment_mode": "pickup", "time_mode": "reserved",
			"expected_start_at": "2020-01-01 10:00:00", "expected_end_at": "2020-01-01 10:00:00",
			"items": []map[string]any{pickupItem(1)},
		})
		if status != http.StatusConflict || env.Code != 40900 || !strings.Contains(env.Message, "时段") {
			t.Fatalf("past slot want 409 with slot hint, got %d/%d (%s)", status, env.Code, env.Message)
		}
		tomorrow := time.Now().In(testLoc).AddDate(0, 0, 1).Format("2006-01-02")
		status, env = createOrder(t, customerToken, map[string]any{
			"store_id": merchantA.StoreID, "fulfillment_mode": "pickup", "time_mode": "reserved",
			"expected_start_at": tomorrow + " 00:45:00", "expected_end_at": tomorrow + " 00:45:00",
			"items": []map[string]any{pickupItem(1)},
		})
		if status != http.StatusConflict || env.Code != 40900 || !strings.Contains(env.Message, "时段") {
			t.Fatalf("misaligned slot want 409 with slot hint, got %d/%d (%s)", status, env.Code, env.Message)
		}
		_, _, deliverySlots := fetchSlots(t, merchantA.StoreID, "tomorrow", "delivery")
		slot := deliverySlots.Slots[0]
		status, env = createOrder(t, customerToken, map[string]any{
			"store_id": merchantA.StoreID, "fulfillment_mode": "delivery", "time_mode": "reserved",
			"expected_start_at": slot.StartAt, "expected_end_at": slot.StartAt,
			"address_id": addr1.ID,
			"items": []map[string]any{
				{"product_id": hotLatte.ID, "spec_option_ids": []uint64{hotOpts["中杯"], hotOpts["热"]}, "qty": 1},
			},
		})
		if status != http.StatusConflict || env.Code != 40900 || !strings.Contains(env.Message, "时段") {
			t.Fatalf("delivery wrong end want 409 with slot hint, got %d/%d (%s)", status, env.Code, env.Message)
		}

		// 非营业时间门店：尽快取餐与今日预约均被拒
		closedOpen, closedClose := "00:00", "01:00"
		if nowMin < 60 {
			closedOpen, closedClose = "02:00", "04:00"
		}
		closedPayload := sampleMerchantPayload("order_owner_closed")
		closedPayload.Name, closedPayload.StoreName, closedPayload.StoreAddress = "白昼咖啡", "安福路店", "安福路 96 号"
		closedPayload.OpenTime, closedPayload.CloseTime = closedOpen, closedClose
		closedMerchant := createApprovedMerchant(t, adminToken, closedPayload)
		status, env = createOrder(t, customerToken, map[string]any{
			"store_id": closedMerchant.StoreID, "fulfillment_mode": "pickup", "time_mode": "asap",
			"items": []map[string]any{pickupItem(1)},
		})
		if status != http.StatusConflict || env.Code != 40900 {
			t.Fatalf("asap on closed store want 409, got %d/%d (%s)", status, env.Code, env.Message)
		}

		// 门店停用
		mustMerchantAction(t, adminToken, merchantA.ID, "disable", "disabled")
		status, env = createOrder(t, customerToken, pickupPayload(3400, []map[string]any{pickupItem(1)}))
		if status != http.StatusConflict || env.Code != 40900 || !strings.Contains(env.Message, "停止营业") {
			t.Fatalf("disabled store want 409 with closed hint, got %d/%d (%s)", status, env.Code, env.Message)
		}
		mustMerchantAction(t, adminToken, merchantA.ID, "enable", "active")
	})

	t.Run("concurrent orders get unique order numbers and pickup codes", func(t *testing.T) {
		_, _, pickupSlots := fetchSlots(t, merchantA.StoreID, "tomorrow", "pickup")
		slot := pickupSlots.Slots[0]
		const total = 6
		payload := map[string]any{
			"store_id":                    merchantA.StoreID,
			"fulfillment_mode":            "pickup",
			"time_mode":                   "reserved",
			"expected_start_at":           slot.StartAt,
			"expected_end_at":             slot.EndAt,
			"expected_total_amount_cents": 3000,
			"items": []map[string]any{
				{"product_id": hotLatte.ID, "spec_option_ids": []uint64{hotOpts["中杯"], hotOpts["热"]}, "qty": 1},
			},
		}
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}

		type result struct {
			status int
			env    envelope
			err    error
		}
		results := make(chan result, total)
		var wg sync.WaitGroup
		for i := 0; i < total; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req, err := http.NewRequest(http.MethodPost, baseURL+"/api/customer/v1/orders", bytes.NewReader(body))
				if err != nil {
					results <- result{err: err}
					return
				}
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+customerToken)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					results <- result{err: err}
					return
				}
				defer resp.Body.Close()
				var env envelope
				if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
					results <- result{status: resp.StatusCode, err: err}
					return
				}
				results <- result{status: resp.StatusCode, env: env}
			}()
		}
		wg.Wait()
		close(results)

		orderNos := make(map[string]bool)
		codes := make(map[string]bool)
		for res := range results {
			if res.err != nil {
				t.Fatalf("concurrent order request error: %v", res.err)
			}
			if res.status != http.StatusCreated || res.env.Code != 0 {
				t.Fatalf("concurrent order failed: %d/%d (%s)", res.status, res.env.Code, res.env.Message)
			}
			order := decodeOrder(t, res.env)
			if orderNos[order.OrderNo] {
				t.Fatalf("duplicate order_no generated: %s", order.OrderNo)
			}
			if codes[order.PickupCode] {
				t.Fatalf("duplicate pickup code generated: %s", order.PickupCode)
			}
			orderNos[order.OrderNo] = true
			codes[order.PickupCode] = true
		}
		if len(orderNos) != total || len(codes) != total {
			t.Fatalf("want %d unique order numbers and codes, got %d/%d", total, len(orderNos), len(codes))
		}
	})
}
