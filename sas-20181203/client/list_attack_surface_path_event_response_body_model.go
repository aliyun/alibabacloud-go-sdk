// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAttackSurfacePathEventResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAttackSurfacePathEventList(v []*ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) *ListAttackSurfacePathEventResponseBody
	GetAttackSurfacePathEventList() []*ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList
	SetPageInfo(v *ListAttackSurfacePathEventResponseBodyPageInfo) *ListAttackSurfacePathEventResponseBody
	GetPageInfo() *ListAttackSurfacePathEventResponseBodyPageInfo
	SetRequestId(v string) *ListAttackSurfacePathEventResponseBody
	GetRequestId() *string
}

type ListAttackSurfacePathEventResponseBody struct {
	// The list of attack surface path events. Each item corresponds to an attack path that ends at the specified asset.
	AttackSurfacePathEventList []*ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList `json:"AttackSurfacePathEventList,omitempty" xml:"AttackSurfacePathEventList,omitempty" type:"Repeated"`
	// The pagination information.
	PageInfo *ListAttackSurfacePathEventResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 3956048F-9D73-5EDB-834B-4827BB48****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAttackSurfacePathEventResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAttackSurfacePathEventResponseBody) GoString() string {
	return s.String()
}

func (s *ListAttackSurfacePathEventResponseBody) GetAttackSurfacePathEventList() []*ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	return s.AttackSurfacePathEventList
}

func (s *ListAttackSurfacePathEventResponseBody) GetPageInfo() *ListAttackSurfacePathEventResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListAttackSurfacePathEventResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAttackSurfacePathEventResponseBody) SetAttackSurfacePathEventList(v []*ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) *ListAttackSurfacePathEventResponseBody {
	s.AttackSurfacePathEventList = v
	return s
}

func (s *ListAttackSurfacePathEventResponseBody) SetPageInfo(v *ListAttackSurfacePathEventResponseBodyPageInfo) *ListAttackSurfacePathEventResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListAttackSurfacePathEventResponseBody) SetRequestId(v string) *ListAttackSurfacePathEventResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBody) Validate() error {
	if s.AttackSurfacePathEventList != nil {
		for _, item := range s.AttackSurfacePathEventList {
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

type ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList struct {
	// The ID of the path event.
	//
	// example:
	//
	// 123
	EventId *int64 `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The time when the path was last discovered. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1742869699000
	LastTime *int64 `json:"LastTime,omitempty" xml:"LastTime,omitempty"`
	// The length of the path, which is the number of nodes included in the path.
	//
	// example:
	//
	// 5
	PathLength *int32 `json:"PathLength,omitempty" xml:"PathLength,omitempty"`
	// The path name description. The readable text is returned in the language specified by Lang.
	//
	// example:
	//
	// Internet Exposure attack path to expose
	PathNameDesc *string `json:"PathNameDesc,omitempty" xml:"PathNameDesc,omitempty"`
	// The list of path type tags, which indicates the combination of attack techniques used in the path.
	PathType []*string `json:"PathType,omitempty" xml:"PathType,omitempty" type:"Repeated"`
	// The list of path type descriptions, which corresponds to PathType one by one. The readable text is returned in the language specified by Lang.
	PathTypeDesc []*string `json:"PathTypeDesc,omitempty" xml:"PathTypeDesc,omitempty" type:"Repeated"`
	// The risk level of the path. Valid values:
	//
	// - **high**: High risk. The score is not lower than the high-risk threshold, which is 80 by default.
	//
	// - **medium**: Medium risk. The score is not lower than the medium-risk threshold, which is 50 by default.
	//
	// - **low**: Low risk. The score is lower than the medium-risk threshold.
	//
	// The thresholds are configurable on the server side.
	//
	// example:
	//
	// high
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The total number of risks on the path, which is the sum of the number of risks at each node on the path.
	//
	// example:
	//
	// 3
	RiskNodeCount *int32 `json:"RiskNodeCount,omitempty" xml:"RiskNodeCount,omitempty"`
	// The security score of the path. A higher score indicates a higher risk. The score is calculated based on the weighted sum of the number of risk nodes, the number of sensitive assets, and the path length. The maximum score is 10, and the score is rounded to two decimal places. The weights are configurable on the server side. The risk level is determined by comparing this score with thresholds.
	//
	// example:
	//
	// 6.72
	SecurityScore *float32 `json:"SecurityScore,omitempty" xml:"SecurityScore,omitempty"`
}

func (s ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) String() string {
	return dara.Prettify(s)
}

func (s ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GoString() string {
	return s.String()
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetEventId() *int64 {
	return s.EventId
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetLastTime() *int64 {
	return s.LastTime
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetPathLength() *int32 {
	return s.PathLength
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetPathNameDesc() *string {
	return s.PathNameDesc
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetPathType() []*string {
	return s.PathType
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetPathTypeDesc() []*string {
	return s.PathTypeDesc
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetRiskNodeCount() *int32 {
	return s.RiskNodeCount
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) GetSecurityScore() *float32 {
	return s.SecurityScore
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetEventId(v int64) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.EventId = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetLastTime(v int64) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.LastTime = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetPathLength(v int32) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.PathLength = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetPathNameDesc(v string) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.PathNameDesc = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetPathType(v []*string) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.PathType = v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetPathTypeDesc(v []*string) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.PathTypeDesc = v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetRiskLevel(v string) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.RiskLevel = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetRiskNodeCount(v int32) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.RiskNodeCount = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) SetSecurityScore(v float32) *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList {
	s.SecurityScore = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyAttackSurfacePathEventList) Validate() error {
	return dara.Validate(s)
}

type ListAttackSurfacePathEventResponseBodyPageInfo struct {
	// The number of entries displayed on the current page during paging in a paged query.
	//
	// example:
	//
	// 0
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The page number of the current page displayed during paging in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries returned per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of attack paths that end at the specified asset and meet the filter conditions.
	//
	// example:
	//
	// 0
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListAttackSurfacePathEventResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListAttackSurfacePathEventResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) SetCount(v int32) *ListAttackSurfacePathEventResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) SetCurrentPage(v int32) *ListAttackSurfacePathEventResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) SetPageSize(v int32) *ListAttackSurfacePathEventResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) SetTotalCount(v int32) *ListAttackSurfacePathEventResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListAttackSurfacePathEventResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
