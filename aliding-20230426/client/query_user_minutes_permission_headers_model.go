// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserMinutesPermissionHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *QueryUserMinutesPermissionHeaders
	GetCommonHeaders() map[string]*string
	SetAccountContext(v *QueryUserMinutesPermissionHeadersAccountContext) *QueryUserMinutesPermissionHeaders
	GetAccountContext() *QueryUserMinutesPermissionHeadersAccountContext
}

type QueryUserMinutesPermissionHeaders struct {
	CommonHeaders  map[string]*string                               `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	AccountContext *QueryUserMinutesPermissionHeadersAccountContext `json:"AccountContext,omitempty" xml:"AccountContext,omitempty" type:"Struct"`
}

func (s QueryUserMinutesPermissionHeaders) String() string {
	return dara.Prettify(s)
}

func (s QueryUserMinutesPermissionHeaders) GoString() string {
	return s.String()
}

func (s *QueryUserMinutesPermissionHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *QueryUserMinutesPermissionHeaders) GetAccountContext() *QueryUserMinutesPermissionHeadersAccountContext {
	return s.AccountContext
}

func (s *QueryUserMinutesPermissionHeaders) SetCommonHeaders(v map[string]*string) *QueryUserMinutesPermissionHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryUserMinutesPermissionHeaders) SetAccountContext(v *QueryUserMinutesPermissionHeadersAccountContext) *QueryUserMinutesPermissionHeaders {
	s.AccountContext = v
	return s
}

func (s *QueryUserMinutesPermissionHeaders) Validate() error {
	if s.AccountContext != nil {
		if err := s.AccountContext.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryUserMinutesPermissionHeadersAccountContext struct {
	// This parameter is required.
	//
	// example:
	//
	// 012345
	AccountId *string `json:"accountId,omitempty" xml:"accountId,omitempty"`
}

func (s QueryUserMinutesPermissionHeadersAccountContext) String() string {
	return dara.Prettify(s)
}

func (s QueryUserMinutesPermissionHeadersAccountContext) GoString() string {
	return s.String()
}

func (s *QueryUserMinutesPermissionHeadersAccountContext) GetAccountId() *string {
	return s.AccountId
}

func (s *QueryUserMinutesPermissionHeadersAccountContext) SetAccountId(v string) *QueryUserMinutesPermissionHeadersAccountContext {
	s.AccountId = &v
	return s
}

func (s *QueryUserMinutesPermissionHeadersAccountContext) Validate() error {
	return dara.Validate(s)
}
