// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDomainByInstanceIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *QueryDomainByInstanceIdRequest
	GetInstanceId() *string
	SetLang(v string) *QueryDomainByInstanceIdRequest
	GetLang() *string
	SetUserClientIp(v string) *QueryDomainByInstanceIdRequest
	GetUserClientIp() *string
}

type QueryDomainByInstanceIdRequest struct {
	// The instance ID of the domain name. You can obtain the ID by calling the [QueryDomainList](https://help.aliyun.com/document_detail/67712.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// S20131205001****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The language of the error message returned by the API operation. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// Default value: **en**.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The IP address of the user. You can set this parameter to **127.0.0.1**.
	//
	// example:
	//
	// 127.0.0.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
}

func (s QueryDomainByInstanceIdRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryDomainByInstanceIdRequest) GoString() string {
	return s.String()
}

func (s *QueryDomainByInstanceIdRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *QueryDomainByInstanceIdRequest) GetLang() *string {
	return s.Lang
}

func (s *QueryDomainByInstanceIdRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *QueryDomainByInstanceIdRequest) SetInstanceId(v string) *QueryDomainByInstanceIdRequest {
	s.InstanceId = &v
	return s
}

func (s *QueryDomainByInstanceIdRequest) SetLang(v string) *QueryDomainByInstanceIdRequest {
	s.Lang = &v
	return s
}

func (s *QueryDomainByInstanceIdRequest) SetUserClientIp(v string) *QueryDomainByInstanceIdRequest {
	s.UserClientIp = &v
	return s
}

func (s *QueryDomainByInstanceIdRequest) Validate() error {
	return dara.Validate(s)
}
