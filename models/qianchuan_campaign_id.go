package models

import "encoding/json"

// UnmarshalJSON 兼容千川广告组状态更新接口返回的数字和字符串两种 campaign_id。
func (item *QianchuanBatchCampaignStatusUpdateV10ResponseDataErrorsInner) UnmarshalJSON(data []byte) error {
	type plain QianchuanBatchCampaignStatusUpdateV10ResponseDataErrorsInner
	wire := struct {
		*plain
		ID json.RawMessage `json:"campaign_id"`
	}{plain: (*plain)(item)}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if len(wire.ID) == 0 {
		return nil
	}
	if wire.ID[0] == '"' || string(wire.ID) == "null" {
		return json.Unmarshal(wire.ID, &item.CampaignId)
	}

	// 保留数字原文，避免大整数经 float64 转换后丢失精度。
	var number json.Number
	if err := json.Unmarshal(wire.ID, &number); err != nil {
		return err
	}
	id := number.String()
	item.CampaignId = &id
	return nil
}
