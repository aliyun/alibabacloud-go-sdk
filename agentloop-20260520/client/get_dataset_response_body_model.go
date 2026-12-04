// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDatasetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentSpace(v string) *GetDatasetResponseBody
	GetAgentSpace() *string
	SetCreateTime(v string) *GetDatasetResponseBody
	GetCreateTime() *string
	SetDatasetName(v string) *GetDatasetResponseBody
	GetDatasetName() *string
	SetDescription(v string) *GetDatasetResponseBody
	GetDescription() *string
	SetIsFavorite(v bool) *GetDatasetResponseBody
	GetIsFavorite() *bool
	SetLabels(v map[string][]*string) *GetDatasetResponseBody
	GetLabels() map[string][]*string
	SetRegionId(v string) *GetDatasetResponseBody
	GetRegionId() *string
	SetRequestId(v string) *GetDatasetResponseBody
	GetRequestId() *string
	SetSchema(v map[string]*IndexKey) *GetDatasetResponseBody
	GetSchema() map[string]*IndexKey
	SetTtlDays(v int32) *GetDatasetResponseBody
	GetTtlDays() *int32
	SetUpdateTime(v string) *GetDatasetResponseBody
	GetUpdateTime() *string
}

type GetDatasetResponseBody struct {
	// The name of the agent space.
	//
	// example:
	//
	// sop-agent
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The time when the resource was created in RFC 3339 format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ssZ
	//
	// example:
	//
	// 2026-06-15T10:30:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The name of the dataset.
	//
	// example:
	//
	// product_faq_dataset
	DatasetName *string `json:"datasetName,omitempty" xml:"datasetName,omitempty"`
	// The description of the dataset.
	//
	// example:
	//
	// Product FAQ dataset for semantic search
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Indicates whether the dataset is added to favorites.
	//
	// example:
	//
	// true
	IsFavorite *bool `json:"isFavorite,omitempty" xml:"isFavorite,omitempty"`
	// The labels of the dataset.
	//
	// example:
	//
	// {
	//
	// 	"Agent": ["Member Marketing"]
	//
	// }
	Labels map[string][]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// D17DE39E-6C62-50E3-9EB7-FDE41BB0D43D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The table schema of the dataset.
	//
	// example:
	//
	// {
	//
	// 	"field1": {
	//
	// 		"chn": false,
	//
	// 		"embedding": null,
	//
	// 		"jsonKeys": {
	//
	// 			"test": {
	//
	// 				"chn": true,
	//
	// 				"type": "text"
	//
	// 			}
	//
	// 		},
	//
	// 		"type": "json"
	//
	// 	}
	//
	// }
	Schema map[string]*IndexKey `json:"schema,omitempty" xml:"schema,omitempty"`
	// The data retention period in days.
	//
	// example:
	//
	// 7
	TtlDays *int32 `json:"ttlDays,omitempty" xml:"ttlDays,omitempty"`
	// The time when the resource was last updated in RFC 3339 format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ssZ
	//
	// example:
	//
	// 2026-06-15T11:20:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s GetDatasetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDatasetResponseBody) GoString() string {
	return s.String()
}

func (s *GetDatasetResponseBody) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *GetDatasetResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetDatasetResponseBody) GetDatasetName() *string {
	return s.DatasetName
}

func (s *GetDatasetResponseBody) GetDescription() *string {
	return s.Description
}

func (s *GetDatasetResponseBody) GetIsFavorite() *bool {
	return s.IsFavorite
}

func (s *GetDatasetResponseBody) GetLabels() map[string][]*string {
	return s.Labels
}

func (s *GetDatasetResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *GetDatasetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDatasetResponseBody) GetSchema() map[string]*IndexKey {
	return s.Schema
}

func (s *GetDatasetResponseBody) GetTtlDays() *int32 {
	return s.TtlDays
}

func (s *GetDatasetResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetDatasetResponseBody) SetAgentSpace(v string) *GetDatasetResponseBody {
	s.AgentSpace = &v
	return s
}

func (s *GetDatasetResponseBody) SetCreateTime(v string) *GetDatasetResponseBody {
	s.CreateTime = &v
	return s
}

func (s *GetDatasetResponseBody) SetDatasetName(v string) *GetDatasetResponseBody {
	s.DatasetName = &v
	return s
}

func (s *GetDatasetResponseBody) SetDescription(v string) *GetDatasetResponseBody {
	s.Description = &v
	return s
}

func (s *GetDatasetResponseBody) SetIsFavorite(v bool) *GetDatasetResponseBody {
	s.IsFavorite = &v
	return s
}

func (s *GetDatasetResponseBody) SetLabels(v map[string][]*string) *GetDatasetResponseBody {
	s.Labels = v
	return s
}

func (s *GetDatasetResponseBody) SetRegionId(v string) *GetDatasetResponseBody {
	s.RegionId = &v
	return s
}

func (s *GetDatasetResponseBody) SetRequestId(v string) *GetDatasetResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDatasetResponseBody) SetSchema(v map[string]*IndexKey) *GetDatasetResponseBody {
	s.Schema = v
	return s
}

func (s *GetDatasetResponseBody) SetTtlDays(v int32) *GetDatasetResponseBody {
	s.TtlDays = &v
	return s
}

func (s *GetDatasetResponseBody) SetUpdateTime(v string) *GetDatasetResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *GetDatasetResponseBody) Validate() error {
	return dara.Validate(s)
}
