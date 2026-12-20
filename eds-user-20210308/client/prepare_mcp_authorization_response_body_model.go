// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPrepareMcpAuthorizationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessToken(v string) *PrepareMcpAuthorizationResponseBody
	GetAccessToken() *string
	SetExpiresAt(v int64) *PrepareMcpAuthorizationResponseBody
	GetExpiresAt() *int64
	SetRequestId(v string) *PrepareMcpAuthorizationResponseBody
	GetRequestId() *string
}

type PrepareMcpAuthorizationResponseBody struct {
	// The issued delegated access credential.
	//
	// example:
	//
	// at-2i8qxpv6t1a03****
	AccessToken *string `json:"AccessToken,omitempty" xml:"AccessToken,omitempty"`
	// The expiration time of the token, which is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1798732800000
	ExpiresAt *int64 `json:"ExpiresAt,omitempty" xml:"ExpiresAt,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s PrepareMcpAuthorizationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PrepareMcpAuthorizationResponseBody) GoString() string {
	return s.String()
}

func (s *PrepareMcpAuthorizationResponseBody) GetAccessToken() *string {
	return s.AccessToken
}

func (s *PrepareMcpAuthorizationResponseBody) GetExpiresAt() *int64 {
	return s.ExpiresAt
}

func (s *PrepareMcpAuthorizationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PrepareMcpAuthorizationResponseBody) SetAccessToken(v string) *PrepareMcpAuthorizationResponseBody {
	s.AccessToken = &v
	return s
}

func (s *PrepareMcpAuthorizationResponseBody) SetExpiresAt(v int64) *PrepareMcpAuthorizationResponseBody {
	s.ExpiresAt = &v
	return s
}

func (s *PrepareMcpAuthorizationResponseBody) SetRequestId(v string) *PrepareMcpAuthorizationResponseBody {
	s.RequestId = &v
	return s
}

func (s *PrepareMcpAuthorizationResponseBody) Validate() error {
	return dara.Validate(s)
}
