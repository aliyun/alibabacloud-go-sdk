// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCanTrySasRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFromEcs(v bool) *GetCanTrySasRequest
	GetFromEcs() *bool
	SetLang(v string) *GetCanTrySasRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetCanTrySasRequest
	GetResourceDirectoryAccountId() *int64
}

type GetCanTrySasRequest struct {
	// Specifies whether the request is initiated from the Elastic Compute Service (ECS) console. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	FromEcs *bool `json:"FromEcs,omitempty" xml:"FromEcs,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetCanTrySasRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCanTrySasRequest) GoString() string {
	return s.String()
}

func (s *GetCanTrySasRequest) GetFromEcs() *bool {
	return s.FromEcs
}

func (s *GetCanTrySasRequest) GetLang() *string {
	return s.Lang
}

func (s *GetCanTrySasRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetCanTrySasRequest) SetFromEcs(v bool) *GetCanTrySasRequest {
	s.FromEcs = &v
	return s
}

func (s *GetCanTrySasRequest) SetLang(v string) *GetCanTrySasRequest {
	s.Lang = &v
	return s
}

func (s *GetCanTrySasRequest) SetResourceDirectoryAccountId(v int64) *GetCanTrySasRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetCanTrySasRequest) Validate() error {
	return dara.Validate(s)
}
