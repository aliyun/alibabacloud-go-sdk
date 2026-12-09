// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAIResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeAIResourceResponseBodyData) *DescribeAIResourceResponseBody
	GetData() *DescribeAIResourceResponseBodyData
	SetRequestId(v string) *DescribeAIResourceResponseBody
	GetRequestId() *string
}

type DescribeAIResourceResponseBody struct {
	// The response data.
	//
	// example:
	//
	// {}
	Data *DescribeAIResourceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 06758CAB-1204-5852-A471-29C87D5C1D0F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeAIResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIResourceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAIResourceResponseBody) GetData() *DescribeAIResourceResponseBodyData {
	return s.Data
}

func (s *DescribeAIResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAIResourceResponseBody) SetData(v *DescribeAIResourceResponseBodyData) *DescribeAIResourceResponseBody {
	s.Data = v
	return s
}

func (s *DescribeAIResourceResponseBody) SetRequestId(v string) *DescribeAIResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAIResourceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeAIResourceResponseBodyData struct {
	// Indicates whether the built-in AI resource is enabled.
	//
	// example:
	//
	// true
	EnableAIResource *bool `json:"EnableAIResource,omitempty" xml:"EnableAIResource,omitempty"`
	// The list of resources.
	Items []*DescribeAIResourceResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The total number of records.
	//
	// example:
	//
	// 3
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeAIResourceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIResourceResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeAIResourceResponseBodyData) GetEnableAIResource() *bool {
	return s.EnableAIResource
}

func (s *DescribeAIResourceResponseBodyData) GetItems() []*DescribeAIResourceResponseBodyDataItems {
	return s.Items
}

func (s *DescribeAIResourceResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeAIResourceResponseBodyData) SetEnableAIResource(v bool) *DescribeAIResourceResponseBodyData {
	s.EnableAIResource = &v
	return s
}

func (s *DescribeAIResourceResponseBodyData) SetItems(v []*DescribeAIResourceResponseBodyDataItems) *DescribeAIResourceResponseBodyData {
	s.Items = v
	return s
}

func (s *DescribeAIResourceResponseBodyData) SetTotalCount(v int32) *DescribeAIResourceResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *DescribeAIResourceResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAIResourceResponseBodyDataItems struct {
	// Indicates whether the resource is the built-in default resource.
	//
	// example:
	//
	// true
	IsDefault *bool `json:"IsDefault,omitempty" xml:"IsDefault,omitempty"`
	// The list of model names.
	//
	// example:
	//
	// ["deepseek-v4.1-flash"]
	Models []*string `json:"Models,omitempty" xml:"Models,omitempty" type:"Repeated"`
	// The name of the AI resource.
	//
	// example:
	//
	// default_ai_resource
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The properties of the AI resource, which include multiple key-value pairs.
	//
	// example:
	//
	// {
	//
	//   "ai.endpoint": "http://sdb-***test.selectdbaiapp.pre.apsaradb.com:8000/v1/chat",
	//
	//   "ai.apiKey": "******",
	//
	//   "ai.maxRetries": "3",
	//
	//   "type": "ai",
	//
	//   "version": "1",
	//
	//   "ai.retryDelaySecond": "0",
	//
	//   "ai.temperature": "-1",
	//
	//   "ai.maxToken": "-1",
	//
	//   "ai.anthropicVersion": "2023-06-01",
	//
	//   "ai.providerType": "OPENAI",
	//
	//   "ai.modelName": "deepseek-v4.1-flash",
	//
	//   "id": "1795751636523",
	//
	//   "ai.dimensions": "-1"
	//
	// }
	Properties map[string]interface{} `json:"Properties,omitempty" xml:"Properties,omitempty"`
}

func (s DescribeAIResourceResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeAIResourceResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *DescribeAIResourceResponseBodyDataItems) GetIsDefault() *bool {
	return s.IsDefault
}

func (s *DescribeAIResourceResponseBodyDataItems) GetModels() []*string {
	return s.Models
}

func (s *DescribeAIResourceResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *DescribeAIResourceResponseBodyDataItems) GetProperties() map[string]interface{} {
	return s.Properties
}

func (s *DescribeAIResourceResponseBodyDataItems) SetIsDefault(v bool) *DescribeAIResourceResponseBodyDataItems {
	s.IsDefault = &v
	return s
}

func (s *DescribeAIResourceResponseBodyDataItems) SetModels(v []*string) *DescribeAIResourceResponseBodyDataItems {
	s.Models = v
	return s
}

func (s *DescribeAIResourceResponseBodyDataItems) SetName(v string) *DescribeAIResourceResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *DescribeAIResourceResponseBodyDataItems) SetProperties(v map[string]interface{}) *DescribeAIResourceResponseBodyDataItems {
	s.Properties = v
	return s
}

func (s *DescribeAIResourceResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
