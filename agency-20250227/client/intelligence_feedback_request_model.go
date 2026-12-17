// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceFeedbackRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFeedbackInfo(v string) *IntelligenceFeedbackRequest
	GetFeedbackInfo() *string
	SetFeedbackJson(v string) *IntelligenceFeedbackRequest
	GetFeedbackJson() *string
	SetGroupId(v int64) *IntelligenceFeedbackRequest
	GetGroupId() *int64
	SetOpportunityId(v string) *IntelligenceFeedbackRequest
	GetOpportunityId() *string
	SetOpportunityName(v string) *IntelligenceFeedbackRequest
	GetOpportunityName() *string
	SetTargetStatus(v int32) *IntelligenceFeedbackRequest
	GetTargetStatus() *int32
}

type IntelligenceFeedbackRequest struct {
	// The feedback information. This parameter is required when TargetStatus is set to 3 or 4.
	//
	// example:
	//
	// Contacted the customer. The customer has placed an order
	FeedbackInfo *string `json:"FeedbackInfo,omitempty" xml:"FeedbackInfo,omitempty"`
	// The structured feedback in JSON format.
	//
	// example:
	//
	// {"wechatcontact":"No","employee_count":"1","OVMaaS":"1","rd_staff_count":"1","OVCloud":"1"}
	FeedbackJson *string `json:"FeedbackJson,omitempty" xml:"FeedbackJson,omitempty"`
	// The ID of the intelligence group.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12331
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The ID of the associated opportunity.
	//
	// example:
	//
	// 202610121123
	OpportunityId *string `json:"OpportunityId,omitempty" xml:"OpportunityId,omitempty"`
	// The name of the associated opportunity.
	//
	// example:
	//
	// Cloud migration opportunity
	OpportunityName *string `json:"OpportunityName,omitempty" xml:"OpportunityName,omitempty"`
	// The target status. Valid values: 2: following up, 3: no intention, 4: intention.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	TargetStatus *int32 `json:"TargetStatus,omitempty" xml:"TargetStatus,omitempty"`
}

func (s IntelligenceFeedbackRequest) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceFeedbackRequest) GoString() string {
	return s.String()
}

func (s *IntelligenceFeedbackRequest) GetFeedbackInfo() *string {
	return s.FeedbackInfo
}

func (s *IntelligenceFeedbackRequest) GetFeedbackJson() *string {
	return s.FeedbackJson
}

func (s *IntelligenceFeedbackRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *IntelligenceFeedbackRequest) GetOpportunityId() *string {
	return s.OpportunityId
}

func (s *IntelligenceFeedbackRequest) GetOpportunityName() *string {
	return s.OpportunityName
}

func (s *IntelligenceFeedbackRequest) GetTargetStatus() *int32 {
	return s.TargetStatus
}

func (s *IntelligenceFeedbackRequest) SetFeedbackInfo(v string) *IntelligenceFeedbackRequest {
	s.FeedbackInfo = &v
	return s
}

func (s *IntelligenceFeedbackRequest) SetFeedbackJson(v string) *IntelligenceFeedbackRequest {
	s.FeedbackJson = &v
	return s
}

func (s *IntelligenceFeedbackRequest) SetGroupId(v int64) *IntelligenceFeedbackRequest {
	s.GroupId = &v
	return s
}

func (s *IntelligenceFeedbackRequest) SetOpportunityId(v string) *IntelligenceFeedbackRequest {
	s.OpportunityId = &v
	return s
}

func (s *IntelligenceFeedbackRequest) SetOpportunityName(v string) *IntelligenceFeedbackRequest {
	s.OpportunityName = &v
	return s
}

func (s *IntelligenceFeedbackRequest) SetTargetStatus(v int32) *IntelligenceFeedbackRequest {
	s.TargetStatus = &v
	return s
}

func (s *IntelligenceFeedbackRequest) Validate() error {
	return dara.Validate(s)
}
