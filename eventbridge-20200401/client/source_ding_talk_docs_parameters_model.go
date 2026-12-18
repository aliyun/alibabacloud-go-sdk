// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSourceDingTalkDocsParameters interface {
	dara.Model
	String() string
	GoString() string
	SetAppKey(v string) *SourceDingTalkDocsParameters
	GetAppKey() *string
	SetAppSecret(v string) *SourceDingTalkDocsParameters
	GetAppSecret() *string
	SetLoadMode(v string) *SourceDingTalkDocsParameters
	GetLoadMode() *string
	SetUserId(v string) *SourceDingTalkDocsParameters
	GetUserId() *string
	SetWorkspaceName(v string) *SourceDingTalkDocsParameters
	GetWorkspaceName() *string
}

type SourceDingTalkDocsParameters struct {
	// The AppKey (Client ID) of the DingTalk internal enterprise application, obtained after creating an application on the DingTalk Open Platform.
	//
	// example:
	//
	// dingxxxxxxxxxxxx
	AppKey *string `json:"AppKey,omitempty" xml:"AppKey,omitempty"`
	// The AppSecret (Client Secret) of the DingTalk internal enterprise application, obtained after creating an application on the DingTalk Open Platform.
	//
	// example:
	//
	// yO3hEYiSjkBVxxxx
	AppSecret *string `json:"AppSecret,omitempty" xml:"AppSecret,omitempty"`
	// The document load mode. Valid values: block (split by first-level blocks, one event per document block, supports block-level resumption within the document) and single (one event per entire document). Default value: single.
	//
	// example:
	//
	// single
	LoadMode *string `json:"LoadMode,omitempty" xml:"LoadMode,omitempty"`
	// The userId of the operator, which can be viewed in the address book of the DingTalk Admin Console and must be a member of the target knowledge base. The connector automatically exchanges it for a unionId.
	//
	// example:
	//
	// 012345678901234567
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The name of the DingTalk knowledge base, which requires an exact match.
	//
	// example:
	//
	// Product Documentation Center
	WorkspaceName *string `json:"WorkspaceName,omitempty" xml:"WorkspaceName,omitempty"`
}

func (s SourceDingTalkDocsParameters) String() string {
	return dara.Prettify(s)
}

func (s SourceDingTalkDocsParameters) GoString() string {
	return s.String()
}

func (s *SourceDingTalkDocsParameters) GetAppKey() *string {
	return s.AppKey
}

func (s *SourceDingTalkDocsParameters) GetAppSecret() *string {
	return s.AppSecret
}

func (s *SourceDingTalkDocsParameters) GetLoadMode() *string {
	return s.LoadMode
}

func (s *SourceDingTalkDocsParameters) GetUserId() *string {
	return s.UserId
}

func (s *SourceDingTalkDocsParameters) GetWorkspaceName() *string {
	return s.WorkspaceName
}

func (s *SourceDingTalkDocsParameters) SetAppKey(v string) *SourceDingTalkDocsParameters {
	s.AppKey = &v
	return s
}

func (s *SourceDingTalkDocsParameters) SetAppSecret(v string) *SourceDingTalkDocsParameters {
	s.AppSecret = &v
	return s
}

func (s *SourceDingTalkDocsParameters) SetLoadMode(v string) *SourceDingTalkDocsParameters {
	s.LoadMode = &v
	return s
}

func (s *SourceDingTalkDocsParameters) SetUserId(v string) *SourceDingTalkDocsParameters {
	s.UserId = &v
	return s
}

func (s *SourceDingTalkDocsParameters) SetWorkspaceName(v string) *SourceDingTalkDocsParameters {
	s.WorkspaceName = &v
	return s
}

func (s *SourceDingTalkDocsParameters) Validate() error {
	return dara.Validate(s)
}
