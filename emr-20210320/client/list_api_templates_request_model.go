// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApiTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApiName(v string) *ListApiTemplatesRequest
	GetApiName() *string
	SetMaxResults(v int32) *ListApiTemplatesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListApiTemplatesRequest
	GetNextToken() *string
	SetRegionId(v string) *ListApiTemplatesRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *ListApiTemplatesRequest
	GetResourceGroupId() *string
	SetTemplateId(v string) *ListApiTemplatesRequest
	GetTemplateId() *string
	SetTemplateIds(v []*string) *ListApiTemplatesRequest
	GetTemplateIds() []*string
	SetTemplateName(v string) *ListApiTemplatesRequest
	GetTemplateName() *string
}

type ListApiTemplatesRequest struct {
	// The name of the API operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// CreateCluster
	ApiName *string `json:"ApiName,omitempty" xml:"ApiName,omitempty"`
	// The maximum number of records to return per request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that specifies the position from which to start reading.
	//
	// example:
	//
	// DD6B1B2A-5837-5237-ABE4-FF0C89568980
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmzabjyop****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The ID of the cluster template.
	//
	// example:
	//
	// at-41b4c6a0fc63****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The list of API template IDs.
	//
	// example:
	//
	// ["AT-****"]
	TemplateIds []*string `json:"TemplateIds,omitempty" xml:"TemplateIds,omitempty" type:"Repeated"`
	// The name of the cluster template.
	//
	// example:
	//
	// DATALAKE template
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s ListApiTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListApiTemplatesRequest) GoString() string {
	return s.String()
}

func (s *ListApiTemplatesRequest) GetApiName() *string {
	return s.ApiName
}

func (s *ListApiTemplatesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListApiTemplatesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListApiTemplatesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListApiTemplatesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListApiTemplatesRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ListApiTemplatesRequest) GetTemplateIds() []*string {
	return s.TemplateIds
}

func (s *ListApiTemplatesRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *ListApiTemplatesRequest) SetApiName(v string) *ListApiTemplatesRequest {
	s.ApiName = &v
	return s
}

func (s *ListApiTemplatesRequest) SetMaxResults(v int32) *ListApiTemplatesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListApiTemplatesRequest) SetNextToken(v string) *ListApiTemplatesRequest {
	s.NextToken = &v
	return s
}

func (s *ListApiTemplatesRequest) SetRegionId(v string) *ListApiTemplatesRequest {
	s.RegionId = &v
	return s
}

func (s *ListApiTemplatesRequest) SetResourceGroupId(v string) *ListApiTemplatesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListApiTemplatesRequest) SetTemplateId(v string) *ListApiTemplatesRequest {
	s.TemplateId = &v
	return s
}

func (s *ListApiTemplatesRequest) SetTemplateIds(v []*string) *ListApiTemplatesRequest {
	s.TemplateIds = v
	return s
}

func (s *ListApiTemplatesRequest) SetTemplateName(v string) *ListApiTemplatesRequest {
	s.TemplateName = &v
	return s
}

func (s *ListApiTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
