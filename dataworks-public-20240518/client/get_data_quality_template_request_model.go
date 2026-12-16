// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDataQualityTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *GetDataQualityTemplateRequest
	GetId() *string
}

type GetDataQualityTemplateRequest struct {
	// The ID of the data quality rule template. You can use the `Id` returned when the template is created, or obtain it from `PageInfo.DataQualityTemplates[].Id` in the response of [ListDataQualityTemplates](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListDataQualityTemplates).
	//
	// example:
	//
	// USER_DEFINED:2001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s GetDataQualityTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDataQualityTemplateRequest) GoString() string {
	return s.String()
}

func (s *GetDataQualityTemplateRequest) GetId() *string {
	return s.Id
}

func (s *GetDataQualityTemplateRequest) SetId(v string) *GetDataQualityTemplateRequest {
	s.Id = &v
	return s
}

func (s *GetDataQualityTemplateRequest) Validate() error {
	return dara.Validate(s)
}
