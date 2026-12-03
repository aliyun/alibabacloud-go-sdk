// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspacesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListWorkspacesResponseBodyData) *ListWorkspacesResponseBody
	GetData() *ListWorkspacesResponseBodyData
	SetRequestId(v string) *ListWorkspacesResponseBody
	GetRequestId() *string
}

type ListWorkspacesResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *ListWorkspacesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListWorkspacesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBody) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBody) GetData() *ListWorkspacesResponseBodyData {
	return s.Data
}

func (s *ListWorkspacesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListWorkspacesResponseBody) SetData(v *ListWorkspacesResponseBodyData) *ListWorkspacesResponseBody {
	s.Data = v
	return s
}

func (s *ListWorkspacesResponseBody) SetRequestId(v string) *ListWorkspacesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListWorkspacesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListWorkspacesResponseBodyData struct {
	// 是否还有下一页。为 true 时使用返回的 NextToken 继续查询。
	//
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// 本页查询返回的记录列表。
	//
	// This parameter is required.
	Items []*ListWorkspacesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 单页最多返回的记录数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 分页令牌。继续查询时沿用上一页返回的值，并保持筛选条件一致。
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListWorkspacesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListWorkspacesResponseBodyData) GetItems() []*ListWorkspacesResponseBodyDataItems {
	return s.Items
}

func (s *ListWorkspacesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspacesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspacesResponseBodyData) SetHasMore(v bool) *ListWorkspacesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListWorkspacesResponseBodyData) SetItems(v []*ListWorkspacesResponseBodyDataItems) *ListWorkspacesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListWorkspacesResponseBodyData) SetMaxResults(v int32) *ListWorkspacesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspacesResponseBodyData) SetNextToken(v string) *ListWorkspacesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListWorkspacesResponseBodyData) Validate() error {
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

type ListWorkspacesResponseBodyDataItems struct {
	// 客户VPC ID。
	//
	// example:
	//
	// vpc-bp1example00000000001
	CustomerVpcId *string `json:"CustomerVpcId,omitempty" xml:"CustomerVpcId,omitempty"`
	// 客户VPC地域。
	//
	// example:
	//
	// cn-hangzhou
	CustomerVpcRegion *string `json:"CustomerVpcRegion,omitempty" xml:"CustomerVpcRegion,omitempty"`
	// 对该条目内容或用途的说明。
	//
	// example:
	//
	// 验证测试环境中的登录功能
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 地域 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// 工作空间的唯一标识，可用于查询该空间下的测试资源。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListWorkspacesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyDataItems) GetCustomerVpcId() *string {
	return s.CustomerVpcId
}

func (s *ListWorkspacesResponseBodyDataItems) GetCustomerVpcRegion() *string {
	return s.CustomerVpcRegion
}

func (s *ListWorkspacesResponseBodyDataItems) GetDescription() *string {
	return s.Description
}

func (s *ListWorkspacesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListWorkspacesResponseBodyDataItems) GetRegionId() *string {
	return s.RegionId
}

func (s *ListWorkspacesResponseBodyDataItems) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListWorkspacesResponseBodyDataItems) SetCustomerVpcId(v string) *ListWorkspacesResponseBodyDataItems {
	s.CustomerVpcId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetCustomerVpcRegion(v string) *ListWorkspacesResponseBodyDataItems {
	s.CustomerVpcRegion = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetDescription(v string) *ListWorkspacesResponseBodyDataItems {
	s.Description = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetName(v string) *ListWorkspacesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetRegionId(v string) *ListWorkspacesResponseBodyDataItems {
	s.RegionId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetWorkspaceId(v string) *ListWorkspacesResponseBodyDataItems {
	s.WorkspaceId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) Validate() error {
	return dara.Validate(s)
}
