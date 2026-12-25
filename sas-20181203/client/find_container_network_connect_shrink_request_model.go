// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindContainerNetworkConnectShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteriaType(v string) *FindContainerNetworkConnectShrinkRequest
	GetCriteriaType() *string
	SetCurrentPage(v int64) *FindContainerNetworkConnectShrinkRequest
	GetCurrentPage() *int64
	SetDstNodeShrink(v string) *FindContainerNetworkConnectShrinkRequest
	GetDstNodeShrink() *string
	SetEndTime(v int64) *FindContainerNetworkConnectShrinkRequest
	GetEndTime() *int64
	SetPageSize(v int64) *FindContainerNetworkConnectShrinkRequest
	GetPageSize() *int64
	SetResourceDirectoryAccountId(v int64) *FindContainerNetworkConnectShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetSrcNodeShrink(v string) *FindContainerNetworkConnectShrinkRequest
	GetSrcNodeShrink() *string
	SetStartTime(v int64) *FindContainerNetworkConnectShrinkRequest
	GetStartTime() *int64
}

type FindContainerNetworkConnectShrinkRequest struct {
	// The query type of the element to query. Valid values:
	//
	// - **NODE**: Node information.
	//
	// - **EDGE**: Connection information.
	//
	// > This parameter is required. If it is not provided, the API returns HTTP 400 with the error code -101.
	//
	// example:
	//
	// EDGE
	CriteriaType *string `json:"CriteriaType,omitempty" xml:"CriteriaType,omitempty"`
	// The page number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int64 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The destination node information, which is used to filter destination nodes.
	//
	// > Both **SrcNode*	- and **DstNode*	- must be provided. If either parameter is not provided, the API returns HTTP 400 with the error code -101.
	//
	// > If **NodeType*	- is set to **app**, you must provide **ClusterId**, **Namespace**, and **AppName*	- at the same time. If any of them is missing, the API returns HTTP 500 with the error code -100. If **NodeType*	- is set to **internet**, specify the nodes by using **NodeIds**.
	DstNodeShrink *string `json:"DstNode,omitempty" xml:"DstNode,omitempty"`
	// The end time of the network connectivity. The value is a UNIX timestamp in milliseconds.
	//
	// > Both **StartTime*	- and **EndTime*	- must be provided, and **StartTime*	- must be earlier than **EndTime**. The interval between them cannot exceed 7 days. If either parameter is not provided or the requirements are not met, the API returns HTTP 400 with the fault error code -101.
	//
	// example:
	//
	// 1649260799999
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The maximum number of entries to return on each page during paging in a paged query. Default value: 20. If this parameter is left empty, 20 entries are returned by default.
	//
	// > Do not leave this parameter empty.
	//
	// example:
	//
	// 20
	PageSize                   *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source node information, which is used to filter source nodes.
	//
	// > Both **SrcNode*	- and **DstNode*	- must be provided. If either parameter is not provided, the API returns HTTP 400 with the error code -101.
	//
	// > If **NodeType*	- is set to **app**, you must provide **ClusterId**, **Namespace**, and **AppName*	- at the same time. If any of them is missing, the API returns HTTP 500 with the error code -100. If **NodeType*	- is set to **internet**, specify the nodes by using **NodeIds**.
	SrcNodeShrink *string `json:"SrcNode,omitempty" xml:"SrcNode,omitempty"`
	// The start time of the network connectivity. The value is a UNIX timestamp in milliseconds.
	//
	// > Both **StartTime*	- and **EndTime*	- must be provided, and **StartTime*	- must be earlier than **EndTime**. The interval between them cannot exceed 7 days. If either parameter is not provided or the requirements are not met, the API returns HTTP 400 with the fault error code -101.
	//
	// example:
	//
	// 1666886400000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s FindContainerNetworkConnectShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s FindContainerNetworkConnectShrinkRequest) GoString() string {
	return s.String()
}

func (s *FindContainerNetworkConnectShrinkRequest) GetCriteriaType() *string {
	return s.CriteriaType
}

func (s *FindContainerNetworkConnectShrinkRequest) GetCurrentPage() *int64 {
	return s.CurrentPage
}

func (s *FindContainerNetworkConnectShrinkRequest) GetDstNodeShrink() *string {
	return s.DstNodeShrink
}

func (s *FindContainerNetworkConnectShrinkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *FindContainerNetworkConnectShrinkRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *FindContainerNetworkConnectShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *FindContainerNetworkConnectShrinkRequest) GetSrcNodeShrink() *string {
	return s.SrcNodeShrink
}

func (s *FindContainerNetworkConnectShrinkRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *FindContainerNetworkConnectShrinkRequest) SetCriteriaType(v string) *FindContainerNetworkConnectShrinkRequest {
	s.CriteriaType = &v
	return s
}

func (s *FindContainerNetworkConnectShrinkRequest) SetCurrentPage(v int64) *FindContainerNetworkConnectShrinkRequest {
	s.CurrentPage = &v
	return s
}

func (s *FindContainerNetworkConnectShrinkRequest) SetDstNodeShrink(v string) *FindContainerNetworkConnectShrinkRequest {
	s.DstNodeShrink = &v
	return s
}

func (s *FindContainerNetworkConnectShrinkRequest) SetEndTime(v int64) *FindContainerNetworkConnectShrinkRequest {
	s.EndTime = &v
	return s
}

func (s *FindContainerNetworkConnectShrinkRequest) SetPageSize(v int64) *FindContainerNetworkConnectShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *FindContainerNetworkConnectShrinkRequest) SetResourceDirectoryAccountId(v int64) *FindContainerNetworkConnectShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *FindContainerNetworkConnectShrinkRequest) SetSrcNodeShrink(v string) *FindContainerNetworkConnectShrinkRequest {
	s.SrcNodeShrink = &v
	return s
}

func (s *FindContainerNetworkConnectShrinkRequest) SetStartTime(v int64) *FindContainerNetworkConnectShrinkRequest {
	s.StartTime = &v
	return s
}

func (s *FindContainerNetworkConnectShrinkRequest) Validate() error {
	return dara.Validate(s)
}
