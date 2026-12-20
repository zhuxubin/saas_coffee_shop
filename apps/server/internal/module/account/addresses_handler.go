package account

import (
	"net/http"
	"strconv"

	"doppio/server/internal/apperr"
	"doppio/server/internal/httpx"

	"github.com/zeromicro/go-zero/rest/pathvar"
)

type addressDTO struct {
	ID            uint64 `json:"id"`
	ContactName   string `json:"contact_name"`
	ContactPhone  string `json:"contact_phone"`
	DetailAddress string `json:"detail_address"`
	IsDefault     bool   `json:"is_default"`
}

func toAddressDTO(address *Address) addressDTO {
	return addressDTO{
		ID:            address.ID,
		ContactName:   address.ContactName,
		ContactPhone:  address.ContactPhone,
		DetailAddress: address.DetailAddress,
		IsDefault:     address.IsDefault,
	}
}

func addressIDPathVar(r *http.Request) (uint64, error) {
	id, err := strconv.ParseUint(pathvar.Vars(r)["id"], 10, 64)
	if err != nil || id == 0 {
		return 0, apperr.Invalid("地址 ID 无效")
	}
	return id, nil
}

// ListAddresses 返回当前顾客的收货地址列表。
func (h *Handler) ListAddresses(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	addresses, err := h.svc.ListAddresses(r.Context(), customerID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := make([]addressDTO, 0, len(addresses))
	for i := range addresses {
		list = append(list, toAddressDTO(&addresses[i]))
	}
	httpx.OK(w, map[string]any{"list": list, "total": len(list)})
}

// CreateAddress 新增收货地址。
func (h *Handler) CreateAddress(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var in AddressInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Fail(w, err)
		return
	}
	address, err := h.svc.CreateAddress(r.Context(), customerID, in)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Created(w, toAddressDTO(address))
}

// UpdateAddress 修改收货地址。
func (h *Handler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	addressID, err := addressIDPathVar(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var in AddressInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Fail(w, err)
		return
	}
	address, err := h.svc.UpdateAddress(r.Context(), customerID, addressID, in)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toAddressDTO(address))
}

// DeleteAddress 删除收货地址。
func (h *Handler) DeleteAddress(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	addressID, err := addressIDPathVar(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := h.svc.DeleteAddress(r.Context(), customerID, addressID); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, map[string]any{"id": addressID})
}

// SetDefaultAddress 将指定地址设为默认地址。
func (h *Handler) SetDefaultAddress(w http.ResponseWriter, r *http.Request) {
	customerID, err := customerContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	addressID, err := addressIDPathVar(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	address, err := h.svc.SetDefaultAddress(r.Context(), customerID, addressID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, toAddressDTO(address))
}
