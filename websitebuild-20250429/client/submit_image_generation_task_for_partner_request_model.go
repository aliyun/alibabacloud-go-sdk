// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitImageGenerationTaskForPartnerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *SubmitImageGenerationTaskForPartnerRequest
	GetClientToken() *string
	SetItems(v string) *SubmitImageGenerationTaskForPartnerRequest
	GetItems() *string
	SetMeasure(v bool) *SubmitImageGenerationTaskForPartnerRequest
	GetMeasure() *bool
	SetSiteId(v string) *SubmitImageGenerationTaskForPartnerRequest
	GetSiteId() *string
}

type SubmitImageGenerationTaskForPartnerRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// partner-image-request-0001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// [{"prompt":"A bright cafe interior with wooden tables","size":"2048*1536"}]
	Items *string `json:"Items,omitempty" xml:"Items,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// false
	Measure *bool `json:"Measure,omitempty" xml:"Measure,omitempty"`
	// example:
	//
	// site-example
	SiteId *string `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
}

func (s SubmitImageGenerationTaskForPartnerRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitImageGenerationTaskForPartnerRequest) GoString() string {
	return s.String()
}

func (s *SubmitImageGenerationTaskForPartnerRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitImageGenerationTaskForPartnerRequest) GetItems() *string {
	return s.Items
}

func (s *SubmitImageGenerationTaskForPartnerRequest) GetMeasure() *bool {
	return s.Measure
}

func (s *SubmitImageGenerationTaskForPartnerRequest) GetSiteId() *string {
	return s.SiteId
}

func (s *SubmitImageGenerationTaskForPartnerRequest) SetClientToken(v string) *SubmitImageGenerationTaskForPartnerRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerRequest) SetItems(v string) *SubmitImageGenerationTaskForPartnerRequest {
	s.Items = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerRequest) SetMeasure(v bool) *SubmitImageGenerationTaskForPartnerRequest {
	s.Measure = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerRequest) SetSiteId(v string) *SubmitImageGenerationTaskForPartnerRequest {
	s.SiteId = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerRequest) Validate() error {
	return dara.Validate(s)
}
