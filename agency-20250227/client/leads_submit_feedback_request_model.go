// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsSubmitFeedbackRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFeedbackInfo(v string) *LeadsSubmitFeedbackRequest
	GetFeedbackInfo() *string
	SetFeedbackJson(v string) *LeadsSubmitFeedbackRequest
	GetFeedbackJson() *string
	SetLeadsId(v int64) *LeadsSubmitFeedbackRequest
	GetLeadsId() *int64
	SetLeadsStatus(v int32) *LeadsSubmitFeedbackRequest
	GetLeadsStatus() *int32
	SetNoIntentionReason(v string) *LeadsSubmitFeedbackRequest
	GetNoIntentionReason() *string
}

type LeadsSubmitFeedbackRequest struct {
	// The feedback information. This parameter is required when NoIntentionReason is set to other.
	//
	// example:
	//
	// Interested. The customer has placed an order
	FeedbackInfo *string `json:"FeedbackInfo,omitempty" xml:"FeedbackInfo,omitempty"`
	// The structured feedback JSON.
	//
	// example:
	//
	// {"wechatcontact":"No","employee_count":"1","OVMaaS":"1","rd_staff_count":"1","OVCloud":"1"}
	FeedbackJson *string `json:"FeedbackJson,omitempty" xml:"FeedbackJson,omitempty"`
	// The lead ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12321
	LeadsId *int64 `json:"LeadsId,omitempty" xml:"LeadsId,omitempty"`
	// The target lead status. Valid values: 2: Following up. 3: No interest. 4: Interested.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	LeadsStatus *int32 `json:"LeadsStatus,omitempty" xml:"LeadsStatus,omitempty"`
	// The reason for no interest. This parameter is required when LeadsStatus is set to 3. Valid values:
	//
	// - refuse: The customer explicitly refuses contact.
	//
	// - competitor: The customer already uses a competitor.
	//
	// - closed: The customer\"s business is closed.
	//
	// - unreachable: The customer cannot be reached.
	//
	// - other: Other reasons.
	//
	// example:
	//
	// efuse
	NoIntentionReason *string `json:"NoIntentionReason,omitempty" xml:"NoIntentionReason,omitempty"`
}

func (s LeadsSubmitFeedbackRequest) String() string {
	return dara.Prettify(s)
}

func (s LeadsSubmitFeedbackRequest) GoString() string {
	return s.String()
}

func (s *LeadsSubmitFeedbackRequest) GetFeedbackInfo() *string {
	return s.FeedbackInfo
}

func (s *LeadsSubmitFeedbackRequest) GetFeedbackJson() *string {
	return s.FeedbackJson
}

func (s *LeadsSubmitFeedbackRequest) GetLeadsId() *int64 {
	return s.LeadsId
}

func (s *LeadsSubmitFeedbackRequest) GetLeadsStatus() *int32 {
	return s.LeadsStatus
}

func (s *LeadsSubmitFeedbackRequest) GetNoIntentionReason() *string {
	return s.NoIntentionReason
}

func (s *LeadsSubmitFeedbackRequest) SetFeedbackInfo(v string) *LeadsSubmitFeedbackRequest {
	s.FeedbackInfo = &v
	return s
}

func (s *LeadsSubmitFeedbackRequest) SetFeedbackJson(v string) *LeadsSubmitFeedbackRequest {
	s.FeedbackJson = &v
	return s
}

func (s *LeadsSubmitFeedbackRequest) SetLeadsId(v int64) *LeadsSubmitFeedbackRequest {
	s.LeadsId = &v
	return s
}

func (s *LeadsSubmitFeedbackRequest) SetLeadsStatus(v int32) *LeadsSubmitFeedbackRequest {
	s.LeadsStatus = &v
	return s
}

func (s *LeadsSubmitFeedbackRequest) SetNoIntentionReason(v string) *LeadsSubmitFeedbackRequest {
	s.NoIntentionReason = &v
	return s
}

func (s *LeadsSubmitFeedbackRequest) Validate() error {
	return dara.Validate(s)
}
