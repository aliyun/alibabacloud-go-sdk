// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGymsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDesiredState(v string) *ListGymsRequest
	GetDesiredState() *string
	SetKeyword(v string) *ListGymsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListGymsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListGymsRequest
	GetNextToken() *string
	SetStatus(v string) *ListGymsRequest
	GetStatus() *string
	SetType(v string) *ListGymsRequest
	GetType() *string
}

type ListGymsRequest struct {
	// The desired O&M state used for filtering. Valid values: active, draining, and disabled.
	//
	// example:
	//
	// active
	DesiredState *string `json:"desiredState,omitempty" xml:"desiredState,omitempty"`
	// The keyword used to match the displayName or gymId. Maximum length: 64 characters.
	//
	// example:
	//
	// Q&A
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The maximum number of training gyms to return per page. Valid values: 1 to 100. Default value: 50.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token returned from the previous request. Omit this parameter for the first request.
	//
	// example:
	//
	// MTIzNDU2Nzg5MA==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The running status used for filtering. The value is case-insensitive. Valid values: pending, online, degraded, and offline.
	//
	// example:
	//
	// online
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The type of the training gym used for filtering. Currently, only local_gym is supported.
	//
	// example:
	//
	// local_gym
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListGymsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGymsRequest) GoString() string {
	return s.String()
}

func (s *ListGymsRequest) GetDesiredState() *string {
	return s.DesiredState
}

func (s *ListGymsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListGymsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListGymsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListGymsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListGymsRequest) GetType() *string {
	return s.Type
}

func (s *ListGymsRequest) SetDesiredState(v string) *ListGymsRequest {
	s.DesiredState = &v
	return s
}

func (s *ListGymsRequest) SetKeyword(v string) *ListGymsRequest {
	s.Keyword = &v
	return s
}

func (s *ListGymsRequest) SetMaxResults(v int32) *ListGymsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListGymsRequest) SetNextToken(v string) *ListGymsRequest {
	s.NextToken = &v
	return s
}

func (s *ListGymsRequest) SetStatus(v string) *ListGymsRequest {
	s.Status = &v
	return s
}

func (s *ListGymsRequest) SetType(v string) *ListGymsRequest {
	s.Type = &v
	return s
}

func (s *ListGymsRequest) Validate() error {
	return dara.Validate(s)
}
