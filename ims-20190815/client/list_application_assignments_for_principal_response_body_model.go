// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApplicationAssignmentsForPrincipalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationAssignment(v *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment) *ListApplicationAssignmentsForPrincipalResponseBody
	GetApplicationAssignment() *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment
	SetMaxResults(v int32) *ListApplicationAssignmentsForPrincipalResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListApplicationAssignmentsForPrincipalResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListApplicationAssignmentsForPrincipalResponseBody
	GetRequestId() *string
}

type ListApplicationAssignmentsForPrincipalResponseBody struct {
	ApplicationAssignment *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment `json:"ApplicationAssignment,omitempty" xml:"ApplicationAssignment,omitempty" type:"Struct"`
	// The maximum number of results per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// This parameter is returned only when the results are truncated. To retrieve the remaining results, use the NextToken value in the subsequent call.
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

func (s ListApplicationAssignmentsForPrincipalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsForPrincipalResponseBody) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) GetApplicationAssignment() *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment {
	return s.ApplicationAssignment
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) SetApplicationAssignment(v *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment) *ListApplicationAssignmentsForPrincipalResponseBody {
	s.ApplicationAssignment = v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) SetMaxResults(v int32) *ListApplicationAssignmentsForPrincipalResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) SetNextToken(v string) *ListApplicationAssignmentsForPrincipalResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) SetRequestId(v string) *ListApplicationAssignmentsForPrincipalResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBody) Validate() error {
	if s.ApplicationAssignment != nil {
		if err := s.ApplicationAssignment.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment struct {
	ApplicationAssignmentInfo []*ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo `json:"ApplicationAssignmentInfo,omitempty" xml:"ApplicationAssignmentInfo,omitempty" type:"Repeated"`
}

func (s ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment) GetApplicationAssignmentInfo() []*ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	return s.ApplicationAssignmentInfo
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment) SetApplicationAssignmentInfo(v []*ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment {
	s.ApplicationAssignmentInfo = v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignment) Validate() error {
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

type ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo struct {
	AppId         *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	CreateTime    *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	PrincipalName *string `json:"PrincipalName,omitempty" xml:"PrincipalName,omitempty"`
	PrincipalType *string `json:"PrincipalType,omitempty" xml:"PrincipalType,omitempty"`
}

func (s ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) GetAppId() *string {
	return s.AppId
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) GetPrincipalName() *string {
	return s.PrincipalName
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) SetAppId(v string) *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	s.AppId = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) SetCreateTime(v string) *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	s.CreateTime = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) SetPrincipalName(v string) *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	s.PrincipalName = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) SetPrincipalType(v string) *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo {
	s.PrincipalType = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponseBodyApplicationAssignmentApplicationAssignmentInfo) Validate() error {
	return dara.Validate(s)
}
