// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableAttackPathRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *ListAvailableAttackPathRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ListAvailableAttackPathRequest
	GetResourceDirectoryAccountId() *int64
}

type ListAvailableAttackPathRequest struct {
	// The language of the request and response messages. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// en
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListAvailableAttackPathRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableAttackPathRequest) GoString() string {
	return s.String()
}

func (s *ListAvailableAttackPathRequest) GetLang() *string {
	return s.Lang
}

func (s *ListAvailableAttackPathRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAvailableAttackPathRequest) SetLang(v string) *ListAvailableAttackPathRequest {
	s.Lang = &v
	return s
}

func (s *ListAvailableAttackPathRequest) SetResourceDirectoryAccountId(v int64) *ListAvailableAttackPathRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAvailableAttackPathRequest) Validate() error {
	return dara.Validate(s)
}
