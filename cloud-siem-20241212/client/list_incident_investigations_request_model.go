// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentInvestigationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncidentUuid(v string) *ListIncidentInvestigationsRequest
	GetIncidentUuid() *string
	SetLang(v string) *ListIncidentInvestigationsRequest
	GetLang() *string
	SetMaxResults(v int32) *ListIncidentInvestigationsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListIncidentInvestigationsRequest
	GetNextToken() *string
	SetPageNumber(v int32) *ListIncidentInvestigationsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListIncidentInvestigationsRequest
	GetPageSize() *int32
	SetRegionId(v string) *ListIncidentInvestigationsRequest
	GetRegionId() *string
	SetRoleFor(v int64) *ListIncidentInvestigationsRequest
	GetRoleFor() *int64
}

type ListIncidentInvestigationsRequest struct {
	// The unique identifier of the incident. You can obtain this value from the response of the ListIncidents operation.
	//
	// example:
	//
	// 85ea4241-798f-4684-a876-65d4f0c3****
	IncidentUuid *string `json:"IncidentUuid,omitempty" xml:"IncidentUuid,omitempty"`
	// The language of the returned message. Valid values: zh: Chinese. en: English. Explicitly specify this parameter.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The reserved maximum number of records to return in a single query. The current query returns a maximum of 100 records. You can omit this parameter.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The reserved pagination token. The current query does not support using this token to retrieve the next page. You can omit this parameter.
	//
	// example:
	//
	// AAAAASLVeIxed4466E0LVmGkzwS6hJKd9DGVGMDRM6Lu****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The reserved page number parameter. Default value: 1. The current query does not paginate by page number. You can omit this parameter.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The reserved number of records per page. Default value: 100. Maximum value: 100. The current query does not adjust the number of returned records based on this parameter. You can omit this parameter.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region where the data management center of Cloud Threat Detection and Response (CTDR) is located. Use cn-hangzhou for the Chinese mainland and ap-southeast-1 for regions outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The UID of the member accounts specified when the administrator switches to the member accounts view.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
}

func (s ListIncidentInvestigationsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentInvestigationsRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentInvestigationsRequest) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *ListIncidentInvestigationsRequest) GetLang() *string {
	return s.Lang
}

func (s *ListIncidentInvestigationsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListIncidentInvestigationsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIncidentInvestigationsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListIncidentInvestigationsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListIncidentInvestigationsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListIncidentInvestigationsRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *ListIncidentInvestigationsRequest) SetIncidentUuid(v string) *ListIncidentInvestigationsRequest {
	s.IncidentUuid = &v
	return s
}

func (s *ListIncidentInvestigationsRequest) SetLang(v string) *ListIncidentInvestigationsRequest {
	s.Lang = &v
	return s
}

func (s *ListIncidentInvestigationsRequest) SetMaxResults(v int32) *ListIncidentInvestigationsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListIncidentInvestigationsRequest) SetNextToken(v string) *ListIncidentInvestigationsRequest {
	s.NextToken = &v
	return s
}

func (s *ListIncidentInvestigationsRequest) SetPageNumber(v int32) *ListIncidentInvestigationsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListIncidentInvestigationsRequest) SetPageSize(v int32) *ListIncidentInvestigationsRequest {
	s.PageSize = &v
	return s
}

func (s *ListIncidentInvestigationsRequest) SetRegionId(v string) *ListIncidentInvestigationsRequest {
	s.RegionId = &v
	return s
}

func (s *ListIncidentInvestigationsRequest) SetRoleFor(v int64) *ListIncidentInvestigationsRequest {
	s.RoleFor = &v
	return s
}

func (s *ListIncidentInvestigationsRequest) Validate() error {
	return dara.Validate(s)
}
