// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserMinutesPermissionShrinkHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *QueryUserMinutesPermissionShrinkHeaders
	GetCommonHeaders() map[string]*string
	SetAccountContextShrink(v string) *QueryUserMinutesPermissionShrinkHeaders
	GetAccountContextShrink() *string
}

type QueryUserMinutesPermissionShrinkHeaders struct {
	CommonHeaders        map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	AccountContextShrink *string            `json:"AccountContext,omitempty" xml:"AccountContext,omitempty"`
}

func (s QueryUserMinutesPermissionShrinkHeaders) String() string {
	return dara.Prettify(s)
}

func (s QueryUserMinutesPermissionShrinkHeaders) GoString() string {
	return s.String()
}

func (s *QueryUserMinutesPermissionShrinkHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *QueryUserMinutesPermissionShrinkHeaders) GetAccountContextShrink() *string {
	return s.AccountContextShrink
}

func (s *QueryUserMinutesPermissionShrinkHeaders) SetCommonHeaders(v map[string]*string) *QueryUserMinutesPermissionShrinkHeaders {
	s.CommonHeaders = v
	return s
}

func (s *QueryUserMinutesPermissionShrinkHeaders) SetAccountContextShrink(v string) *QueryUserMinutesPermissionShrinkHeaders {
	s.AccountContextShrink = &v
	return s
}

func (s *QueryUserMinutesPermissionShrinkHeaders) Validate() error {
	return dara.Validate(s)
}
