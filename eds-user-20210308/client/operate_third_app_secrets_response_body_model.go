// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateThirdAppSecretsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *OperateThirdAppSecretsResponseBody
	GetRequestId() *string
	SetSecret(v string) *OperateThirdAppSecretsResponseBody
	GetSecret() *string
}

type OperateThirdAppSecretsResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The third-party application key returned by this operation.
	//
	// example:
	//
	// a1B2************************z9Y8
	Secret *string `json:"Secret,omitempty" xml:"Secret,omitempty"`
}

func (s OperateThirdAppSecretsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OperateThirdAppSecretsResponseBody) GoString() string {
	return s.String()
}

func (s *OperateThirdAppSecretsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OperateThirdAppSecretsResponseBody) GetSecret() *string {
	return s.Secret
}

func (s *OperateThirdAppSecretsResponseBody) SetRequestId(v string) *OperateThirdAppSecretsResponseBody {
	s.RequestId = &v
	return s
}

func (s *OperateThirdAppSecretsResponseBody) SetSecret(v string) *OperateThirdAppSecretsResponseBody {
	s.Secret = &v
	return s
}

func (s *OperateThirdAppSecretsResponseBody) Validate() error {
	return dara.Validate(s)
}
