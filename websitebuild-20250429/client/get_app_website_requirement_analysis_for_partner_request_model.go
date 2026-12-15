// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppWebsiteRequirementAnalysisForPartnerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetAppWebsiteRequirementAnalysisForPartnerRequest
	GetInstanceId() *string
}

type GetAppWebsiteRequirementAnalysisForPartnerRequest struct {
	// The ID of the customer website instance. Design service authorization for the current site is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// app-example-123456
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s GetAppWebsiteRequirementAnalysisForPartnerRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAppWebsiteRequirementAnalysisForPartnerRequest) GoString() string {
	return s.String()
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerRequest) SetInstanceId(v string) *GetAppWebsiteRequirementAnalysisForPartnerRequest {
	s.InstanceId = &v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerRequest) Validate() error {
	return dara.Validate(s)
}
