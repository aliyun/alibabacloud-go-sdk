// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChokePointNodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetChokePointNodeList(v []*ListChokePointNodeResponseBodyChokePointNodeList) *ListChokePointNodeResponseBody
	GetChokePointNodeList() []*ListChokePointNodeResponseBodyChokePointNodeList
	SetPageInfo(v *ListChokePointNodeResponseBodyPageInfo) *ListChokePointNodeResponseBody
	GetPageInfo() *ListChokePointNodeResponseBodyPageInfo
	SetRequestId(v string) *ListChokePointNodeResponseBody
	GetRequestId() *string
}

type ListChokePointNodeResponseBody struct {
	// The list of choke points.
	ChokePointNodeList []*ListChokePointNodeResponseBodyChokePointNodeList `json:"ChokePointNodeList,omitempty" xml:"ChokePointNodeList,omitempty" type:"Repeated"`
	// The pagination information.
	PageInfo *ListChokePointNodeResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 3B3F3A90-46A5-4023-A2D8-D68B14262F96
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListChokePointNodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListChokePointNodeResponseBody) GoString() string {
	return s.String()
}

func (s *ListChokePointNodeResponseBody) GetChokePointNodeList() []*ListChokePointNodeResponseBodyChokePointNodeList {
	return s.ChokePointNodeList
}

func (s *ListChokePointNodeResponseBody) GetPageInfo() *ListChokePointNodeResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListChokePointNodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListChokePointNodeResponseBody) SetChokePointNodeList(v []*ListChokePointNodeResponseBodyChokePointNodeList) *ListChokePointNodeResponseBody {
	s.ChokePointNodeList = v
	return s
}

func (s *ListChokePointNodeResponseBody) SetPageInfo(v *ListChokePointNodeResponseBodyPageInfo) *ListChokePointNodeResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListChokePointNodeResponseBody) SetRequestId(v string) *ListChokePointNodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListChokePointNodeResponseBody) Validate() error {
	if s.ChokePointNodeList != nil {
		for _, item := range s.ChokePointNodeList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListChokePointNodeResponseBodyChokePointNodeList struct {
	// The details of the node. The value is a JSON string, and the content varies based on the node type.
	//
	// example:
	//
	// {"key":"value"}
	NodeDetail *string `json:"NodeDetail,omitempty" xml:"NodeDetail,omitempty"`
	// The name of the node.
	//
	// example:
	//
	// admin-role
	NodeName *string `json:"NodeName,omitempty" xml:"NodeName,omitempty"`
	// The node type. Valid values: role, user_group, access_key, host, bucket, mag, and credential. The actual values are subject to the server configuration.
	//
	// example:
	//
	// host
	NodeType *string `json:"NodeType,omitempty" xml:"NodeType,omitempty"`
	// The UUID of the choke point.
	//
	// example:
	//
	// cp-8vb3a9f2d1e0****
	NodeUuid *string `json:"NodeUuid,omitempty" xml:"NodeUuid,omitempty"`
	// The number of sensitive assets associated with the node.
	//
	// example:
	//
	// 2
	SensitiveAssetCount *int32 `json:"SensitiveAssetCount,omitempty" xml:"SensitiveAssetCount,omitempty"`
	// The number of attack paths that pass through the node.
	//
	// example:
	//
	// 5
	ThroughPathCount *int32 `json:"ThroughPathCount,omitempty" xml:"ThroughPathCount,omitempty"`
}

func (s ListChokePointNodeResponseBodyChokePointNodeList) String() string {
	return dara.Prettify(s)
}

func (s ListChokePointNodeResponseBodyChokePointNodeList) GoString() string {
	return s.String()
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) GetNodeDetail() *string {
	return s.NodeDetail
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) GetNodeName() *string {
	return s.NodeName
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) GetNodeType() *string {
	return s.NodeType
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) GetNodeUuid() *string {
	return s.NodeUuid
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) GetSensitiveAssetCount() *int32 {
	return s.SensitiveAssetCount
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) GetThroughPathCount() *int32 {
	return s.ThroughPathCount
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) SetNodeDetail(v string) *ListChokePointNodeResponseBodyChokePointNodeList {
	s.NodeDetail = &v
	return s
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) SetNodeName(v string) *ListChokePointNodeResponseBodyChokePointNodeList {
	s.NodeName = &v
	return s
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) SetNodeType(v string) *ListChokePointNodeResponseBodyChokePointNodeList {
	s.NodeType = &v
	return s
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) SetNodeUuid(v string) *ListChokePointNodeResponseBodyChokePointNodeList {
	s.NodeUuid = &v
	return s
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) SetSensitiveAssetCount(v int32) *ListChokePointNodeResponseBodyChokePointNodeList {
	s.SensitiveAssetCount = &v
	return s
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) SetThroughPathCount(v int32) *ListChokePointNodeResponseBodyChokePointNodeList {
	s.ThroughPathCount = &v
	return s
}

func (s *ListChokePointNodeResponseBodyChokePointNodeList) Validate() error {
	return dara.Validate(s)
}

type ListChokePointNodeResponseBodyPageInfo struct {
	// The number of entries on the current page.
	//
	// example:
	//
	// 10
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 100
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListChokePointNodeResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListChokePointNodeResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListChokePointNodeResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListChokePointNodeResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListChokePointNodeResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListChokePointNodeResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListChokePointNodeResponseBodyPageInfo) SetCount(v int32) *ListChokePointNodeResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListChokePointNodeResponseBodyPageInfo) SetCurrentPage(v int32) *ListChokePointNodeResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListChokePointNodeResponseBodyPageInfo) SetPageSize(v int32) *ListChokePointNodeResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListChokePointNodeResponseBodyPageInfo) SetTotalCount(v int32) *ListChokePointNodeResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListChokePointNodeResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
