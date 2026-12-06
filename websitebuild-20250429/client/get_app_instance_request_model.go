// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *GetAppInstanceRequest
	GetBizId() *string
	SetIncludeInstanceLoginUrl(v bool) *GetAppInstanceRequest
	GetIncludeInstanceLoginUrl() *bool
}

type GetAppInstanceRequest struct {
	// The business ID.
	//
	// example:
	//
	// WS20250801152639000005
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// Optional. Default value: false. If you explicitly set this parameter to true, you must specify BizId. Only the owner of the native instance can apply for a passwordless logon entry to the console.
	IncludeInstanceLoginUrl *bool `json:"IncludeInstanceLoginUrl,omitempty" xml:"IncludeInstanceLoginUrl,omitempty"`
}

func (s GetAppInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAppInstanceRequest) GoString() string {
	return s.String()
}

func (s *GetAppInstanceRequest) GetBizId() *string {
	return s.BizId
}

func (s *GetAppInstanceRequest) GetIncludeInstanceLoginUrl() *bool {
	return s.IncludeInstanceLoginUrl
}

func (s *GetAppInstanceRequest) SetBizId(v string) *GetAppInstanceRequest {
	s.BizId = &v
	return s
}

func (s *GetAppInstanceRequest) SetIncludeInstanceLoginUrl(v bool) *GetAppInstanceRequest {
	s.IncludeInstanceLoginUrl = &v
	return s
}

func (s *GetAppInstanceRequest) Validate() error {
	return dara.Validate(s)
}
