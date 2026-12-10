// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelProviderTemplatesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListModelProviderTemplatesResponseBodyData) *ListModelProviderTemplatesResponseBody
	GetData() []*ListModelProviderTemplatesResponseBodyData
	SetPageNumber(v int32) *ListModelProviderTemplatesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListModelProviderTemplatesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListModelProviderTemplatesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListModelProviderTemplatesResponseBody
	GetTotalCount() *int32
}

type ListModelProviderTemplatesResponseBody struct {
	// The list of returned data objects.
	Data []*ListModelProviderTemplatesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The current page number of the query results.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of query results.
	//
	// example:
	//
	// 30
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListModelProviderTemplatesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListModelProviderTemplatesResponseBody) GoString() string {
	return s.String()
}

func (s *ListModelProviderTemplatesResponseBody) GetData() []*ListModelProviderTemplatesResponseBodyData {
	return s.Data
}

func (s *ListModelProviderTemplatesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListModelProviderTemplatesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListModelProviderTemplatesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListModelProviderTemplatesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListModelProviderTemplatesResponseBody) SetData(v []*ListModelProviderTemplatesResponseBodyData) *ListModelProviderTemplatesResponseBody {
	s.Data = v
	return s
}

func (s *ListModelProviderTemplatesResponseBody) SetPageNumber(v int32) *ListModelProviderTemplatesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBody) SetPageSize(v int32) *ListModelProviderTemplatesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBody) SetRequestId(v string) *ListModelProviderTemplatesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBody) SetTotalCount(v int32) *ListModelProviderTemplatesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListModelProviderTemplatesResponseBodyData struct {
	// The JSON object of the model provider configuration.
	//
	// example:
	//
	// {
	//
	// 	"api": "openai-completions",
	//
	// 	"apiKey": "sk-xxxx",
	//
	// 	"baseUrl": "https://dashscope.aliyuncs.com/compatible-mode/v1"
	//
	// }
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The description of the model provider template.
	//
	// example:
	//
	// Alibaba Cloud Model Studio provider
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Indicates whether the Wuying security gateway proxy is enabled.
	//
	// example:
	//
	// true
	EnableWuyingProxy *bool `json:"EnableWuyingProxy,omitempty" xml:"EnableWuyingProxy,omitempty"`
	// The number of added models visible to the caller under this configuration. If the configuration is empty, 0 is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	ModelCount *int32 `json:"ModelCount,omitempty" xml:"ModelCount,omitempty"`
	// The visible model groups that the provider configuration has joined. The groups are sorted by group ID in ascending order. If no groups are joined, an empty array is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"ModelTemplateId":"mt-123456","ModelTemplateName":"研发组"}]
	ModelTemplates []*ListModelProviderTemplatesResponseBodyDataModelTemplates `json:"ModelTemplates,omitempty" xml:"ModelTemplates,omitempty" type:"Repeated"`
	// The name of the model provider template.
	//
	// example:
	//
	// Alibaba Cloud Model Studio
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The name of the model provider.
	//
	// example:
	//
	// bailian
	ProviderName *string `json:"ProviderName,omitempty" xml:"ProviderName,omitempty"`
	// The model provider template ID.
	//
	// example:
	//
	// mpt-xxxx
	ProviderTemplateId *string `json:"ProviderTemplateId,omitempty" xml:"ProviderTemplateId,omitempty"`
	// The model provider type.
	//
	// example:
	//
	// WuyingCredit
	ProviderType *string `json:"ProviderType,omitempty" xml:"ProviderType,omitempty"`
	// Indicates whether the platform supports connection tests for the provider configuration. A value of true indicates that connection tests are supported. A value of false indicates that connection tests are not supported. This field does not indicate whether the current credentials are valid.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	SupportConnectionTest *bool `json:"SupportConnectionTest,omitempty" xml:"SupportConnectionTest,omitempty"`
	// The ProviderKey of the Wuying security gateway proxy.
	//
	// example:
	//
	// wuying-key-12345
	WuyingProviderKey *string `json:"WuyingProviderKey,omitempty" xml:"WuyingProviderKey,omitempty"`
}

func (s ListModelProviderTemplatesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListModelProviderTemplatesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListModelProviderTemplatesResponseBodyData) GetConfig() *string {
	return s.Config
}

func (s *ListModelProviderTemplatesResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *ListModelProviderTemplatesResponseBodyData) GetEnableWuyingProxy() *bool {
	return s.EnableWuyingProxy
}

func (s *ListModelProviderTemplatesResponseBodyData) GetModelCount() *int32 {
	return s.ModelCount
}

func (s *ListModelProviderTemplatesResponseBodyData) GetModelTemplates() []*ListModelProviderTemplatesResponseBodyDataModelTemplates {
	return s.ModelTemplates
}

func (s *ListModelProviderTemplatesResponseBodyData) GetName() *string {
	return s.Name
}

func (s *ListModelProviderTemplatesResponseBodyData) GetProviderName() *string {
	return s.ProviderName
}

func (s *ListModelProviderTemplatesResponseBodyData) GetProviderTemplateId() *string {
	return s.ProviderTemplateId
}

func (s *ListModelProviderTemplatesResponseBodyData) GetProviderType() *string {
	return s.ProviderType
}

func (s *ListModelProviderTemplatesResponseBodyData) GetSupportConnectionTest() *bool {
	return s.SupportConnectionTest
}

func (s *ListModelProviderTemplatesResponseBodyData) GetWuyingProviderKey() *string {
	return s.WuyingProviderKey
}

func (s *ListModelProviderTemplatesResponseBodyData) SetConfig(v string) *ListModelProviderTemplatesResponseBodyData {
	s.Config = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetDescription(v string) *ListModelProviderTemplatesResponseBodyData {
	s.Description = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetEnableWuyingProxy(v bool) *ListModelProviderTemplatesResponseBodyData {
	s.EnableWuyingProxy = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetModelCount(v int32) *ListModelProviderTemplatesResponseBodyData {
	s.ModelCount = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetModelTemplates(v []*ListModelProviderTemplatesResponseBodyDataModelTemplates) *ListModelProviderTemplatesResponseBodyData {
	s.ModelTemplates = v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetName(v string) *ListModelProviderTemplatesResponseBodyData {
	s.Name = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetProviderName(v string) *ListModelProviderTemplatesResponseBodyData {
	s.ProviderName = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetProviderTemplateId(v string) *ListModelProviderTemplatesResponseBodyData {
	s.ProviderTemplateId = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetProviderType(v string) *ListModelProviderTemplatesResponseBodyData {
	s.ProviderType = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetSupportConnectionTest(v bool) *ListModelProviderTemplatesResponseBodyData {
	s.SupportConnectionTest = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) SetWuyingProviderKey(v string) *ListModelProviderTemplatesResponseBodyData {
	s.WuyingProviderKey = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyData) Validate() error {
	if s.ModelTemplates != nil {
		for _, item := range s.ModelTemplates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListModelProviderTemplatesResponseBodyDataModelTemplates struct {
	// The model group ID.
	//
	// example:
	//
	// mt-123456
	ModelTemplateId *string `json:"ModelTemplateId,omitempty" xml:"ModelTemplateId,omitempty"`
	// The current name of the model group.
	//
	// example:
	//
	// R&D group
	ModelTemplateName *string `json:"ModelTemplateName,omitempty" xml:"ModelTemplateName,omitempty"`
}

func (s ListModelProviderTemplatesResponseBodyDataModelTemplates) String() string {
	return dara.Prettify(s)
}

func (s ListModelProviderTemplatesResponseBodyDataModelTemplates) GoString() string {
	return s.String()
}

func (s *ListModelProviderTemplatesResponseBodyDataModelTemplates) GetModelTemplateId() *string {
	return s.ModelTemplateId
}

func (s *ListModelProviderTemplatesResponseBodyDataModelTemplates) GetModelTemplateName() *string {
	return s.ModelTemplateName
}

func (s *ListModelProviderTemplatesResponseBodyDataModelTemplates) SetModelTemplateId(v string) *ListModelProviderTemplatesResponseBodyDataModelTemplates {
	s.ModelTemplateId = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyDataModelTemplates) SetModelTemplateName(v string) *ListModelProviderTemplatesResponseBodyDataModelTemplates {
	s.ModelTemplateName = &v
	return s
}

func (s *ListModelProviderTemplatesResponseBodyDataModelTemplates) Validate() error {
	return dara.Validate(s)
}
