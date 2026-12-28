// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInstallCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCaptchaCode(v string) *DeleteInstallCodeRequest
	GetCaptchaCode() *string
	SetResourceDirectoryAccountId(v int64) *DeleteInstallCodeRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteInstallCodeRequest struct {
	// The installation code.
	//
	// >You can call the [DescribeInstallCodes](~~DescribeInstallCodes~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1q****
	CaptchaCode *string `json:"CaptchaCode,omitempty" xml:"CaptchaCode,omitempty"`
	// The ID of the member accounts in the resource folder. The member account is an Alibaba Cloud account.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteInstallCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteInstallCodeRequest) GoString() string {
	return s.String()
}

func (s *DeleteInstallCodeRequest) GetCaptchaCode() *string {
	return s.CaptchaCode
}

func (s *DeleteInstallCodeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteInstallCodeRequest) SetCaptchaCode(v string) *DeleteInstallCodeRequest {
	s.CaptchaCode = &v
	return s
}

func (s *DeleteInstallCodeRequest) SetResourceDirectoryAccountId(v int64) *DeleteInstallCodeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteInstallCodeRequest) Validate() error {
	return dara.Validate(s)
}
