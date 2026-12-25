// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListImageBuildRiskItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *ListImageBuildRiskItemRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ListImageBuildRiskItemRequest
	GetResourceDirectoryAccountId() *int64
}

type ListImageBuildRiskItemRequest struct {
	// The language of the request and response messages. Default value: zh. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListImageBuildRiskItemRequest) String() string {
	return dara.Prettify(s)
}

func (s ListImageBuildRiskItemRequest) GoString() string {
	return s.String()
}

func (s *ListImageBuildRiskItemRequest) GetLang() *string {
	return s.Lang
}

func (s *ListImageBuildRiskItemRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListImageBuildRiskItemRequest) SetLang(v string) *ListImageBuildRiskItemRequest {
	s.Lang = &v
	return s
}

func (s *ListImageBuildRiskItemRequest) SetResourceDirectoryAccountId(v int64) *ListImageBuildRiskItemRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListImageBuildRiskItemRequest) Validate() error {
	return dara.Validate(s)
}
