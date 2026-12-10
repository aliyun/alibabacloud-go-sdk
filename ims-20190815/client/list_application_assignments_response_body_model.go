// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApplicationAssignmentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationAssignment(v *ListApplicationAssignmentsResponseBodyApplicationAssignment) *ListApplicationAssignmentsResponseBody
	GetApplicationAssignment() *ListApplicationAssignmentsResponseBodyApplicationAssignment
	SetMaxResults(v int32) *ListApplicationAssignmentsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListApplicationAssignmentsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListApplicationAssignmentsResponseBody
	GetRequestId() *string
}

type ListApplicationAssignmentsResponseBody struct {
	ApplicationAssignment *ListApplicationAssignmentsResponseBodyApplicationAssignment `json:"ApplicationAssignment,omitempty" xml:"ApplicationAssignment,omitempty" type:"Struct"`
	// The maximum number of entries per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// This parameter is returned only when the results are truncated. To retrieve the remaining results, use the NextToken value in the next call.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 4507D1CD-526A-4E2B-A1E2-3AB045D1EE0B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListApplicationAssignmentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsResponseBody) GetApplicationAssignment() *ListApplicationAssignmentsResponseBodyApplicationAssignment {
	return s.ApplicationAssignment
}

func (s *ListApplicationAssignmentsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListApplicationAssignmentsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListApplicationAssignmentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListApplicationAssignmentsResponseBody) SetApplicationAssignment(v *ListApplicationAssignmentsResponseBodyApplicationAssignment) *ListApplicationAssignmentsResponseBody {
	s.ApplicationAssignment = v
	return s
}

func (s *ListApplicationAssignmentsResponseBody) SetMaxResults(v int32) *ListApplicationAssignmentsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListApplicationAssignmentsResponseBody) SetNextToken(v string) *ListApplicationAssignmentsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListApplicationAssignmentsResponseBody) SetRequestId(v string) *ListApplicationAssignmentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListApplicationAssignmentsResponseBody) Validate() error {
	if s.ApplicationAssignment != nil {
		if err := s.ApplicationAssignment.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListApplicationAssignmentsResponseBodyApplicationAssignment struct {
	ApplicationAssignmentInfo []*ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo `json:"ApplicationAssignmentInfo,omitempty" xml:"ApplicationAssignmentInfo,omitempty" type:"Repeated"`
}

func (s ListApplicationAssignmentsResponseBodyApplicationAssignment) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsResponseBodyApplicationAssignment) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignment) GetApplicationAssignmentInfo() []*ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	return s.ApplicationAssignmentInfo
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignment) SetApplicationAssignmentInfo(v []*ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) *ListApplicationAssignmentsResponseBodyApplicationAssignment {
	s.ApplicationAssignmentInfo = v
	return s
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignment) Validate() error {
	if s.ApplicationAssignmentInfo != nil {
		for _, item := range s.ApplicationAssignmentInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo struct {
	AppId         *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	CreateTime    *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	PrincipalName *string `json:"PrincipalName,omitempty" xml:"PrincipalName,omitempty"`
	PrincipalType *string `json:"PrincipalType,omitempty" xml:"PrincipalType,omitempty"`
}

func (s ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) GetAppId() *string {
	return s.AppId
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) GetPrincipalName() *string {
	return s.PrincipalName
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) SetAppId(v string) *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	s.AppId = &v
	return s
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) SetCreateTime(v string) *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	s.CreateTime = &v
	return s
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) SetPrincipalName(v string) *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	s.PrincipalName = &v
	return s
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) SetPrincipalType(v string) *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	s.PrincipalType = &v
	return s
}

func (s *ListApplicationAssignmentsResponseBodyApplicationAssignmentApplicationAssignmentInfo) Validate() error {
	return dara.Validate(s)
}
