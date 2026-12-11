// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetCollaborationGroupBusinessScopeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SetCollaborationGroupBusinessScopeResponseBody
	GetCode() *string
	SetCollaborationGroupId(v string) *SetCollaborationGroupBusinessScopeResponseBody
	GetCollaborationGroupId() *string
	SetMappingStatus(v string) *SetCollaborationGroupBusinessScopeResponseBody
	GetMappingStatus() *string
	SetMessage(v string) *SetCollaborationGroupBusinessScopeResponseBody
	GetMessage() *string
	SetRequestId(v string) *SetCollaborationGroupBusinessScopeResponseBody
	GetRequestId() *string
	SetScopeVersion(v int64) *SetCollaborationGroupBusinessScopeResponseBody
	GetScopeVersion() *int64
}

type SetCollaborationGroupBusinessScopeResponseBody struct {
	// The business status code. Returns the string 200 upon success, or an error code to identify the cause upon failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The ID of the collaboration space, such as cg_123456.
	//
	// example:
	//
	// cg_123456
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The synchronization status of row and column permission mappings.
	//
	// example:
	//
	// MAPPED
	MappingStatus *string `json:"mappingStatus,omitempty" xml:"mappingStatus,omitempty"`
	// The description of the business execution result. Contains a description for the caller to locate the cause upon failure.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The tracking ID of the request, used to troubleshoot call issues.
	//
	// example:
	//
	// 01900000-0000-7000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The version of the business scope after saving.
	//
	// example:
	//
	// 1
	ScopeVersion *int64 `json:"scopeVersion,omitempty" xml:"scopeVersion,omitempty"`
}

func (s SetCollaborationGroupBusinessScopeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetCollaborationGroupBusinessScopeResponseBody) GoString() string {
	return s.String()
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) GetCode() *string {
	return s.Code
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) GetMappingStatus() *string {
	return s.MappingStatus
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) GetScopeVersion() *int64 {
	return s.ScopeVersion
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) SetCode(v string) *SetCollaborationGroupBusinessScopeResponseBody {
	s.Code = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) SetCollaborationGroupId(v string) *SetCollaborationGroupBusinessScopeResponseBody {
	s.CollaborationGroupId = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) SetMappingStatus(v string) *SetCollaborationGroupBusinessScopeResponseBody {
	s.MappingStatus = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) SetMessage(v string) *SetCollaborationGroupBusinessScopeResponseBody {
	s.Message = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) SetRequestId(v string) *SetCollaborationGroupBusinessScopeResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) SetScopeVersion(v int64) *SetCollaborationGroupBusinessScopeResponseBody {
	s.ScopeVersion = &v
	return s
}

func (s *SetCollaborationGroupBusinessScopeResponseBody) Validate() error {
	return dara.Validate(s)
}
