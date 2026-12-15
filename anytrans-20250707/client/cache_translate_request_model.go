// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCacheTranslateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModel(v string) *CacheTranslateRequest
	GetModel() *string
	SetOperation(v string) *CacheTranslateRequest
	GetOperation() *string
	SetSrcText(v string) *CacheTranslateRequest
	GetSrcText() *string
	SetTgtLang(v string) *CacheTranslateRequest
	GetTgtLang() *string
	SetTgtText(v string) *CacheTranslateRequest
	GetTgtText() *string
	SetWorkspaceId(v string) *CacheTranslateRequest
	GetWorkspaceId() *string
}

type CacheTranslateRequest struct {
	Model       *string `json:"model,omitempty" xml:"model,omitempty"`
	Operation   *string `json:"operation,omitempty" xml:"operation,omitempty"`
	SrcText     *string `json:"srcText,omitempty" xml:"srcText,omitempty"`
	TgtLang     *string `json:"tgtLang,omitempty" xml:"tgtLang,omitempty"`
	TgtText     *string `json:"tgtText,omitempty" xml:"tgtText,omitempty"`
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s CacheTranslateRequest) String() string {
	return dara.Prettify(s)
}

func (s CacheTranslateRequest) GoString() string {
	return s.String()
}

func (s *CacheTranslateRequest) GetModel() *string {
	return s.Model
}

func (s *CacheTranslateRequest) GetOperation() *string {
	return s.Operation
}

func (s *CacheTranslateRequest) GetSrcText() *string {
	return s.SrcText
}

func (s *CacheTranslateRequest) GetTgtLang() *string {
	return s.TgtLang
}

func (s *CacheTranslateRequest) GetTgtText() *string {
	return s.TgtText
}

func (s *CacheTranslateRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CacheTranslateRequest) SetModel(v string) *CacheTranslateRequest {
	s.Model = &v
	return s
}

func (s *CacheTranslateRequest) SetOperation(v string) *CacheTranslateRequest {
	s.Operation = &v
	return s
}

func (s *CacheTranslateRequest) SetSrcText(v string) *CacheTranslateRequest {
	s.SrcText = &v
	return s
}

func (s *CacheTranslateRequest) SetTgtLang(v string) *CacheTranslateRequest {
	s.TgtLang = &v
	return s
}

func (s *CacheTranslateRequest) SetTgtText(v string) *CacheTranslateRequest {
	s.TgtText = &v
	return s
}

func (s *CacheTranslateRequest) SetWorkspaceId(v string) *CacheTranslateRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CacheTranslateRequest) Validate() error {
	return dara.Validate(s)
}
