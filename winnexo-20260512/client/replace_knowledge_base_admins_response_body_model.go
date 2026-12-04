// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceKnowledgeBaseAdminsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ReplaceKnowledgeBaseAdminsResponseBody
	GetCode() *string
	SetCreator(v *ReplaceKnowledgeBaseAdminsResponseBodyCreator) *ReplaceKnowledgeBaseAdminsResponseBody
	GetCreator() *ReplaceKnowledgeBaseAdminsResponseBodyCreator
	SetDirectoryId(v string) *ReplaceKnowledgeBaseAdminsResponseBody
	GetDirectoryId() *string
	SetEffectiveApprovers(v []*ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) *ReplaceKnowledgeBaseAdminsResponseBody
	GetEffectiveApprovers() []*ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers
	SetMessage(v string) *ReplaceKnowledgeBaseAdminsResponseBody
	GetMessage() *string
	SetPrincipals(v []*ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) *ReplaceKnowledgeBaseAdminsResponseBody
	GetPrincipals() []*ReplaceKnowledgeBaseAdminsResponseBodyPrincipals
	SetRequestId(v string) *ReplaceKnowledgeBaseAdminsResponseBody
	GetRequestId() *string
}

type ReplaceKnowledgeBaseAdminsResponseBody struct {
	// The response status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The creator.
	Creator *ReplaceKnowledgeBaseAdminsResponseBodyCreator `json:"creator,omitempty" xml:"creator,omitempty" type:"Struct"`
	// The folder ID.
	//
	// example:
	//
	// kb_001
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The effective approvers after user groups are expanded and deduplicated.
	EffectiveApprovers []*ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers `json:"effectiveApprovers,omitempty" xml:"effectiveApprovers,omitempty" type:"Repeated"`
	// The returned message.
	//
	// example:
	//
	// ok
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The configured administrator principals.
	Principals []*ReplaceKnowledgeBaseAdminsResponseBodyPrincipals `json:"principals,omitempty" xml:"principals,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ReplaceKnowledgeBaseAdminsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReplaceKnowledgeBaseAdminsResponseBody) GoString() string {
	return s.String()
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) GetCreator() *ReplaceKnowledgeBaseAdminsResponseBodyCreator {
	return s.Creator
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) GetEffectiveApprovers() []*ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers {
	return s.EffectiveApprovers
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) GetPrincipals() []*ReplaceKnowledgeBaseAdminsResponseBodyPrincipals {
	return s.Principals
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) SetCode(v string) *ReplaceKnowledgeBaseAdminsResponseBody {
	s.Code = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) SetCreator(v *ReplaceKnowledgeBaseAdminsResponseBodyCreator) *ReplaceKnowledgeBaseAdminsResponseBody {
	s.Creator = v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) SetDirectoryId(v string) *ReplaceKnowledgeBaseAdminsResponseBody {
	s.DirectoryId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) SetEffectiveApprovers(v []*ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) *ReplaceKnowledgeBaseAdminsResponseBody {
	s.EffectiveApprovers = v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) SetMessage(v string) *ReplaceKnowledgeBaseAdminsResponseBody {
	s.Message = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) SetPrincipals(v []*ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) *ReplaceKnowledgeBaseAdminsResponseBody {
	s.Principals = v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) SetRequestId(v string) *ReplaceKnowledgeBaseAdminsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBody) Validate() error {
	if s.Creator != nil {
		if err := s.Creator.Validate(); err != nil {
			return err
		}
	}
	if s.EffectiveApprovers != nil {
		for _, item := range s.EffectiveApprovers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Principals != nil {
		for _, item := range s.Principals {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ReplaceKnowledgeBaseAdminsResponseBodyCreator struct {
	// The mutable property.
	//
	// example:
	//
	// true
	Immutable *bool `json:"immutable,omitempty" xml:"immutable,omitempty"`
	// The principal ID.
	//
	// example:
	//
	// 10001
	PrincipalId *string `json:"principalId,omitempty" xml:"principalId,omitempty"`
	// The principal name.
	//
	// example:
	//
	// Zhang San
	PrincipalName *string `json:"principalName,omitempty" xml:"principalName,omitempty"`
	// The principal type.
	//
	// example:
	//
	// USER
	PrincipalType *string `json:"principalType,omitempty" xml:"principalType,omitempty"`
	// The content of the readme file.
	//
	// example:
	//
	// CREATOR
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s ReplaceKnowledgeBaseAdminsResponseBodyCreator) String() string {
	return dara.Prettify(s)
}

func (s ReplaceKnowledgeBaseAdminsResponseBodyCreator) GoString() string {
	return s.String()
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) GetImmutable() *bool {
	return s.Immutable
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) GetPrincipalId() *string {
	return s.PrincipalId
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) GetPrincipalName() *string {
	return s.PrincipalName
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) GetSource() *string {
	return s.Source
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) SetImmutable(v bool) *ReplaceKnowledgeBaseAdminsResponseBodyCreator {
	s.Immutable = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) SetPrincipalId(v string) *ReplaceKnowledgeBaseAdminsResponseBodyCreator {
	s.PrincipalId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) SetPrincipalName(v string) *ReplaceKnowledgeBaseAdminsResponseBodyCreator {
	s.PrincipalName = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) SetPrincipalType(v string) *ReplaceKnowledgeBaseAdminsResponseBodyCreator {
	s.PrincipalType = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) SetSource(v string) *ReplaceKnowledgeBaseAdminsResponseBodyCreator {
	s.Source = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyCreator) Validate() error {
	return dara.Validate(s)
}

type ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers struct {
	// The list of principal IDs that grant the permissions.
	//
	// example:
	//
	// ["10001","group-1"]
	SourcePrincipalIds []*string `json:"sourcePrincipalIds,omitempty" xml:"sourcePrincipalIds,omitempty" type:"Repeated"`
	// The user ID.
	//
	// example:
	//
	// 10001
	UserId *int64 `json:"userId,omitempty" xml:"userId,omitempty"`
	// The username.
	//
	// example:
	//
	// Zhang San
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) String() string {
	return dara.Prettify(s)
}

func (s ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) GoString() string {
	return s.String()
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) GetSourcePrincipalIds() []*string {
	return s.SourcePrincipalIds
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) GetUserId() *int64 {
	return s.UserId
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) GetUserName() *string {
	return s.UserName
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) SetSourcePrincipalIds(v []*string) *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers {
	s.SourcePrincipalIds = v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) SetUserId(v int64) *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers {
	s.UserId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) SetUserName(v string) *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers {
	s.UserName = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyEffectiveApprovers) Validate() error {
	return dara.Validate(s)
}

type ReplaceKnowledgeBaseAdminsResponseBodyPrincipals struct {
	// The mutable property.
	//
	// example:
	//
	// true
	Immutable *bool `json:"immutable,omitempty" xml:"immutable,omitempty"`
	// The employee ID of the person in charge. An empty value indicates that the person in charge is not modified.
	//
	// example:
	//
	// 10001
	PrincipalId *string `json:"principalId,omitempty" xml:"principalId,omitempty"`
	// The principal name.
	//
	// example:
	//
	// Zhang San
	PrincipalName *string `json:"principalName,omitempty" xml:"principalName,omitempty"`
	// The principal type.
	//
	// example:
	//
	// USER
	PrincipalType *string `json:"principalType,omitempty" xml:"principalType,omitempty"`
	// The source of the knowledge base.
	//
	// **XMD*	- represents a service group knowledge base.
	//
	// example:
	//
	// CREATOR
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) String() string {
	return dara.Prettify(s)
}

func (s ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) GoString() string {
	return s.String()
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) GetImmutable() *bool {
	return s.Immutable
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) GetPrincipalId() *string {
	return s.PrincipalId
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) GetPrincipalName() *string {
	return s.PrincipalName
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) GetPrincipalType() *string {
	return s.PrincipalType
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) GetSource() *string {
	return s.Source
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) SetImmutable(v bool) *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals {
	s.Immutable = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) SetPrincipalId(v string) *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals {
	s.PrincipalId = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) SetPrincipalName(v string) *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals {
	s.PrincipalName = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) SetPrincipalType(v string) *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals {
	s.PrincipalType = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) SetSource(v string) *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals {
	s.Source = &v
	return s
}

func (s *ReplaceKnowledgeBaseAdminsResponseBodyPrincipals) Validate() error {
	return dara.Validate(s)
}
