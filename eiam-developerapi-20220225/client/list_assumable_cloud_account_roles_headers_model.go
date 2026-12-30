// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssumableCloudAccountRolesHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *ListAssumableCloudAccountRolesHeaders
	GetCommonHeaders() map[string]*string
	SetAuthorization(v string) *ListAssumableCloudAccountRolesHeaders
	GetAuthorization() *string
}

type ListAssumableCloudAccountRolesHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The OAuth 2.0 access token issued by IDaaS. Use Bearer authentication and keep a space between Bearer and the token.
	//
	// This parameter is required.
	//
	// example:
	//
	// Bearer xxxxxx
	Authorization *string `json:"Authorization,omitempty" xml:"Authorization,omitempty"`
}

func (s ListAssumableCloudAccountRolesHeaders) String() string {
	return dara.Prettify(s)
}

func (s ListAssumableCloudAccountRolesHeaders) GoString() string {
	return s.String()
}

func (s *ListAssumableCloudAccountRolesHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *ListAssumableCloudAccountRolesHeaders) GetAuthorization() *string {
	return s.Authorization
}

func (s *ListAssumableCloudAccountRolesHeaders) SetCommonHeaders(v map[string]*string) *ListAssumableCloudAccountRolesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *ListAssumableCloudAccountRolesHeaders) SetAuthorization(v string) *ListAssumableCloudAccountRolesHeaders {
	s.Authorization = &v
	return s
}

func (s *ListAssumableCloudAccountRolesHeaders) Validate() error {
	return dara.Validate(s)
}
