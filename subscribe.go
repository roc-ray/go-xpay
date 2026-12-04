package xpay

import "context"

// ================= 会员订阅（纯签约+自动续费）接口 =================
//
// 会员订阅不支持沙箱环境，所有接口 env 只能为 0，因此请求体不携带 env 字段。
// 文档：https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/business-capabilities/vips.html

// SendSubscribePrePaymentReq 预通知扣款请求体
type SendSubscribePrePaymentReq struct {
	Openid          string `json:"openid"`            // 用户的openid
	DeductPrice     int64  `json:"deduct_price"`      // 金额/分，属于 [100, 道具价格]
	ProductId       string `json:"product_id"`        // 道具id，需为订阅制道具
	OutContractCode string `json:"out_contract_code"` // 签约时传入的协议号
}

// SendSubscribePrePayment 预通知扣款（POST /xpay/send_subscribe_pre_payment）。
// 非首次扣费前 t-2 日需发送预通知，扣款金额需与预通知一致；
// 预通知发送后扣款必须在 T+2 当日完成，超时需等 T+2+7 后重新预通知。
func (c *Client) SendSubscribePrePayment(ctx context.Context, req SendSubscribePrePaymentReq) error {
	return c.post(ctx, "/xpay/send_subscribe_pre_payment", req, requestOptions{needPaySig: true}, nil)
}

// SubmitSubscribePayOrderReq 发起订阅扣款请求体（会员订阅仅正式环境，不传 env）
type SubmitSubscribePayOrderReq struct {
	Openid       string `json:"openid"`        // 用户的openid
	OfferId      string `json:"offer_id"`      // 米大师侧应用id（mp-支付基础配置中的 offerid）
	BuyQuantity  int64  `json:"buy_quantity"`  // 购买数量，填 1
	CurrencyType string `json:"currency_type"` // 币种，填 CNY
	ProductId    string `json:"product_id"`    // 订阅道具ID
	DeductPrice  int64  `json:"deduct_price"`  // 扣款金额(分)，属于 [1, 道具价格]
	OrderId      string `json:"order_id"`      // 业务订单号，每个订单号只能使用一次
	Attach       string `json:"attach"`        // 透传数据，发货通知时会透传给开发者
}

// SubmitSubscribePayOrder 发起订阅扣款（POST /xpay/submit_subscribe_pay_order）。
// 受理成功仅代表受理成功，不代表扣款成功；扣款成功后通过 xpay_goods_deliver_notify 通知，
// 扣款失败通过 xpay_subscribe_pay_fail_notify 通知。
// 受理成功后如扣款失败，可在 t日~t+6日 重试，同一用户同一道具一小时内仅可重试一次。
func (c *Client) SubmitSubscribePayOrder(ctx context.Context, req SubmitSubscribePayOrderReq) error {
	return c.post(ctx, "/xpay/submit_subscribe_pay_order", req, requestOptions{needPaySig: true}, nil)
}

// CancelSubscribeContractReq 取消订阅合约（解约）请求体
type CancelSubscribeContractReq struct {
	Openid            string `json:"openid"`             // 用户的openid
	TerminationReason string `json:"termination_reason"` // 解约原因（必填）
	ProductId         string `json:"product_id"`         // 道具id，需为订阅制道具（必填）
	OutContractCode   string `json:"out_contract_code"`  // 签约时传入的协议号
}

// CancelSubscribeContract 取消订阅合约（POST /xpay/cancel_subscribe_contract）。
// 解约成功后微信通过 cancel_contract_notify 通知；已解约的协议重复解约视为成功。
func (c *Client) CancelSubscribeContract(ctx context.Context, req CancelSubscribeContractReq) error {
	return c.post(ctx, "/xpay/cancel_subscribe_contract", req, requestOptions{needPaySig: true}, nil)
}
