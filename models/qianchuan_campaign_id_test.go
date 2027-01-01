package models

import (
	"encoding/json"
	"testing"
)

func TestBatchCampaignStatusUpdateCampaignID(t *testing.T) {
	for _, tc := range []struct {
		name, field, want string
	}{
		{"number", `"campaign_id":9007199254740993,`, "9007199254740993"},
		{"string", `"campaign_id":"00123",`, "00123"},
		{"null", `"campaign_id":null,`, ""},
		{"missing", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response QianchuanBatchCampaignStatusUpdateV10Response
			body := `{"data":{"errors":[{` + tc.field + `"error_message":"test"}]}}`
			if err := json.Unmarshal([]byte(body), &response); err != nil {
				t.Fatal(err)
			}
			got := response.Data.Errors[0]
			if got.ErrorMessage == nil || *got.ErrorMessage != "test" {
				t.Fatal("lost error_message")
			}
			if tc.want == "" {
				if got.CampaignId != nil {
					t.Error("expected nil campaign_id")
				}
			} else if got.CampaignId == nil || *got.CampaignId != tc.want {
				t.Errorf("expected campaign_id %q", tc.want)
			}
		})
	}
}

func TestBatchCampaignStatusUpdateInvalidCampaignID(t *testing.T) {
	var item QianchuanBatchCampaignStatusUpdateV10ResponseDataErrorsInner
	if err := json.Unmarshal([]byte(`{"campaign_id":true}`), &item); err == nil {
		t.Error("accepted a boolean campaign_id")
	}
}
