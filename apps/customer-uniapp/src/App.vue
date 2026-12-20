<script setup lang="ts">
import { onLaunch } from '@dcloudio/uni-app'

onLaunch(() => {})
</script>

<style>
page {
  --ink: #141310;
  --muted: #615c54;
  --line: 1px solid #47352a20;
  --paper: radial-gradient(ellipse at 7% 17%, #fff2eb, transparent 54%),
    radial-gradient(ellipse at 96% 8%, #dacbc3, transparent 60%),
    radial-gradient(at 12% 77%, #e6d7c5, transparent 65%),
    linear-gradient(140deg, #efeae8, #e4e3dc 66%, #f2f3ef);
  --paper-soft: radial-gradient(ellipse at 5% 16%, #f6f5ef, transparent 60%),
    radial-gradient(ellipse at 88% 40%, #e7d7cc, transparent 65%),
    linear-gradient(145deg, #e4e7e3, #e3ddd4 60%, #e4ede5);
  --paper-mint: radial-gradient(at 100% 26%, #c3d1c7, transparent 58%),
    radial-gradient(at 2% 77%, #e0d6c5, transparent 65%),
    linear-gradient(138deg, #f2f1eb, #e4ebe5 70%, #e9f6f1);
  background: #e7eaee;
  color: var(--ink);
  font-family: 'Helvetica Neue', 'PingFang SC', 'Microsoft YaHei', sans-serif;
  font-size: 15px;
  line-height: 1.4;
}

/* #ifdef H5 */
uni-tabbar,
.uni-tabbar-bottom {
  display: none !important;
}
/* #endif */

view,
text,
image,
input,
scroll-view {
  box-sizing: border-box;
}

image {
  display: block;
}

.app-page {
  position: relative;
  width: 100%;
  max-width: 480px;
  min-height: 100vh;
  margin: 0 auto;
  padding: calc(14px + env(safe-area-inset-top)) 24px 40px;
  overflow-x: hidden;
  background: var(--paper);
  color: var(--ink);
  isolation: isolate;
  overflow-wrap: anywhere;
}

.app-page.paper-soft {
  background: var(--paper-soft);
}

.app-page.paper-mint {
  background: var(--paper-mint);
}

.app-page.has-nav {
  padding-bottom: 152px;
}

.app-page.has-footer {
  padding-bottom: 156px;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  height: 43px;
  margin: 0 -3px;
}

.t-title {
  display: block;
  margin: 6px 0 20px;
  font-size: 29px;
  font-weight: 650;
  letter-spacing: -1px;
  line-height: 1.35;
}

.t-section {
  display: block;
  margin: 19px 0 10px;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.5px;
  line-height: 1.35;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  font-size: 26px;
  font-weight: 750;
  letter-spacing: -1.4px;
  line-height: 1;
}

.brand-mark {
  display: flex;
  gap: 2px;
  transform: skew(-14deg);
}

.brand-mark::before,
.brand-mark::after {
  content: '';
  width: 13px;
  height: 21px;
  border-radius: 50%;
  background: currentColor;
}

.brand-name {
  font-size: 26px;
  font-weight: 750;
  letter-spacing: -1.4px;
  line-height: 1;
}

.icon-btn {
  position: relative;
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  min-width: 30px;
  min-height: 32px;
}

.bubble {
  position: absolute;
  top: -1px;
  right: -6px;
  min-width: 16px;
  padding: 1px 5px;
  border-radius: 20px;
  background: #181613;
  color: #ffffff;
  font-size: 11px;
  line-height: 1.4;
  text-align: center;
}

.glass {
  border: 1px solid #ffffffa8;
  border-top: 2px solid #ffffffb8;
  border-radius: 28px;
  background: linear-gradient(135deg, #ffffff75, #ffffff30);
  box-shadow: 0 8px 17px #382a241d, 0 2px 4px #6047390d, inset 0 1px 9px #ffffff41;
}

.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.row-side {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.small-text {
  display: block;
  margin: 3px 0;
  font-size: 14px;
  line-height: 1.4;
  color: #554f48;
}

.muted {
  color: var(--muted);
}

.text-btn {
  font-size: 15px;
  font-weight: 600;
  color: var(--ink);
}

.text-btn.danger {
  color: #a53a2a;
}

.small-pill {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: 4px;
  padding: 6px 10px;
  border-radius: 28px;
  font-size: 13px;
  font-weight: 500;
}

.round-arrow {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: #111111;
  color: #ffffff;
}

.primary-btn {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 56px;
  border-radius: 50px;
  background: #10100f;
  color: #ffffff;
  font-size: 18px;
  font-weight: 600;
  letter-spacing: 0.1px;
  box-shadow: 0 9px 21px #29201448;
  transition: filter 0.15s, transform 0.15s;
}

.primary-btn:active {
  transform: scale(0.975);
  filter: brightness(0.88);
}

.primary-btn.disabled {
  opacity: 0.55;
}

.primary-btn .btn-arrow {
  position: absolute;
  top: 50%;
  right: 23px;
  display: flex;
  align-items: center;
  transform: translateY(-50%);
}

.footer-bar {
  position: fixed;
  left: 50%;
  bottom: 0;
  z-index: 30;
  width: 100%;
  max-width: 480px;
  padding: 16px 22px calc(28px + env(safe-area-inset-bottom));
  background: linear-gradient(transparent, #eeeae4 52%, #eceae4);
  transform: translateX(-50%);
  pointer-events: none;
}

.footer-bar > * {
  pointer-events: auto;
}

.tab-nav-wrap {
  position: fixed;
  left: 50%;
  bottom: 0;
  z-index: 30;
  width: 100%;
  max-width: 480px;
  padding: 16px 22px calc(28px + env(safe-area-inset-bottom));
  background: linear-gradient(transparent, #eeeae4 52%, #eceae4);
  transform: translateX(-50%);
  pointer-events: none;
}

.tab-nav {
  display: flex;
  align-items: center;
  justify-content: space-around;
  width: 100%;
  height: 56px;
  padding: 0 12px;
  border-radius: 50px;
  background: #10100f;
  box-shadow: 0 9px 21px #29201448;
  color: #ffffff;
  pointer-events: auto;
}

.tab-nav-item {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 51px;
  height: 39px;
  border-radius: 27px;
}

.tab-nav-item.selected {
  background: #ffffff3d;
}

.segment {
  display: flex;
  padding: 4px;
  border-radius: 25px;
  background: #5b4a3813;
  box-shadow: inset 0 1px 3px #3e2e1612;
}

.segment-item {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: center;
  height: 34px;
  border-radius: 24px;
  font-size: 15px;
  font-weight: 600;
}

.segment-item.on {
  background: #fffaf3;
  box-shadow: 0 3px 7px #0002;
}

.bill-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 0;
  font-size: 16px;
  font-weight: 550;
}

.bill-row.total {
  margin-top: 10px;
  padding-top: 18px;
  border-top: var(--line);
  font-size: 23px;
  font-weight: 700;
}

.bill-value {
  flex: none;
  white-space: nowrap;
}

.compact-row {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 9px 0;
  border-bottom: var(--line);
}

.compact-img {
  flex: none;
  width: 65px;
  height: 58px;
  filter: drop-shadow(0 5px 6px #39241638);
}

.compact-body {
  flex: 1;
  min-width: 0;
}

.compact-name {
  display: block;
  font-size: 17px;
  font-weight: 650;
  letter-spacing: -0.3px;
  line-height: 1.35;
}

.compact-amount {
  flex: none;
  font-size: 17px;
  font-weight: 650;
  white-space: nowrap;
}

.drink-img {
  display: block;
  filter: drop-shadow(1px 9px 8px #3d241f45);
}

.img-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 18px;
  background: #5b4a3812;
  color: #8a7f70;
}

.img-placeholder.compact-img {
  border-radius: 14px;
  filter: none;
}

.img-placeholder.cross-img {
  border-radius: 16px;
  filter: none;
}

.product-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 106px;
  border-bottom: var(--line);
}

.prod-info {
  display: flex;
  flex: 1;
  align-items: center;
  align-self: stretch;
  gap: 14px;
  min-width: 0;
  text-align: left;
}

.prod-img {
  flex: none;
  width: 30%;
  max-width: 104px;
  height: 84px;
}

.prod-text {
  flex: 1;
  min-width: 0;
}

.prod-name {
  display: block;
  font-size: 17px;
  font-weight: 650;
  letter-spacing: -0.3px;
  line-height: 1.35;
}

.prod-price {
  display: block;
  font-size: 18px;
  font-weight: 650;
}

.add-btn {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 35px;
  height: 35px;
  border-radius: 11px;
}

.bag-line {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  min-height: 128px;
  padding: 13px 0;
  border-bottom: var(--line);
}

.bag-line-img {
  flex: none;
  width: 30%;
  max-width: 104px;
  height: 98px;
}

.bag-line-body {
  flex: 1;
  min-width: 0;
}

.bag-line-name {
  display: block;
  font-size: 19px;
  font-weight: 650;
  letter-spacing: -0.4px;
  line-height: 1.35;
}

.bag-line-price {
  flex: none;
  font-size: 19px;
  font-weight: 650;
  white-space: nowrap;
}

.counter {
  display: flex;
  align-items: center;
  justify-content: space-around;
  width: 117px;
  height: 37px;
  margin: 7px 0 0 auto;
  border-radius: 28px;
}

.counter-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
}

.counter-qty {
  font-size: 16px;
  font-weight: 650;
}

.cross-card {
  display: flex;
  align-items: center;
  gap: 14px;
  width: 100%;
  margin: 21px 0 18px;
  padding: 15px;
}

.cross-img {
  flex: none;
  width: 26%;
  max-width: 88px;
  height: 76px;
  filter: drop-shadow(0 5px 6px #39241638);
}

.cross-body {
  flex: 1;
  min-width: 0;
}

.cross-title {
  display: block;
  font-size: 19px;
  font-weight: 650;
  letter-spacing: -0.4px;
  line-height: 1.35;
}

.cross-tail {
  flex: none;
  margin-left: auto;
}

.shoplink {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 16px 2px;
  border-top: var(--line);
  font-size: 16px;
  font-weight: 600;
  text-align: left;
}

.shoplink-tail {
  display: inline-flex;
  flex: none;
  align-items: center;
  margin-left: auto;
}

.tick {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 1.5px solid var(--ink);
  border-radius: 6px;
  color: transparent;
}

.tick.on {
  border-color: #111111;
  background: #111111;
  color: #ffffff;
}

.form-field {
  display: block;
  margin-bottom: 17px;
  font-weight: 550;
}

.form-field-label {
  display: block;
  margin-bottom: 7px;
}

.form-input {
  display: block;
  width: 100%;
  height: 46px;
  margin-top: 7px;
  padding: 11px 14px;
  border: 1px solid #2a1e151c;
  border-radius: 13px;
  background: #ffffff85;
  color: var(--ink);
  font-size: 15px;
  font-weight: 400;
}

.sheet-veil {
  position: fixed;
  inset: 0;
  z-index: 90;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  background: #20181544;
  backdrop-filter: blur(3px);
}

.sheet-panel {
  position: relative;
  width: 100%;
  max-width: 480px;
  max-height: 84vh;
  padding: 25px 25px calc(40px + env(safe-area-inset-bottom));
  overflow-y: auto;
  border-radius: 32px 32px 0 0;
  background: var(--paper);
  color: var(--ink);
}

.sheet-close {
  position: absolute;
  top: 20px;
  right: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
}

.sheet-title {
  display: block;
  margin: 2px 40px 22px 0;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.5px;
  line-height: 1.35;
}

.sheet-text {
  display: block;
  margin: 18px 0;
  font-size: 15px;
}

.sheet-state {
  padding: 28px 8px;
  text-align: center;
  font-size: 14px;
  color: var(--muted);
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-top: 100px;
  text-align: center;
}

.empty-title {
  display: block;
  margin: 15px 0 30px;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.5px;
}

.state-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  margin-top: 90px;
  text-align: center;
  font-size: 14px;
  color: var(--muted);
}

.retry-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-top: 10px;
  padding: 7px 20px;
  border-radius: 999px;
  background: #10100f;
  color: #ffffff;
  font-size: 13px;
  font-weight: 600;
}

.cancel-link {
  display: flex;
  justify-content: center;
  margin-top: 16px;
  font-size: 14px;
  font-weight: 600;
  color: #a53a2a;
}
</style>
