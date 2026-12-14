// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryTransferInByInstanceIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *QueryTransferInByInstanceIdRequest
	GetInstanceId() *string
	SetLang(v string) *QueryTransferInByInstanceIdRequest
	GetLang() *string
	SetUserClientIp(v string) *QueryTransferInByInstanceIdRequest
	GetUserClientIp() *string
}

type QueryTransferInByInstanceIdRequest struct {
	// The instance ID. You can obtain the instance ID by calling the [QueryTransferInList](https://api.aliyun.com/api/Domain/2018-01-29/QueryTransferInList) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// S20181T0WLI85212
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
	// The IP address of the client.
	//
	// example:
	//
	// 127.0.0.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
}

func (s QueryTransferInByInstanceIdRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryTransferInByInstanceIdRequest) GoString() string {
	return s.String()
}

func (s *QueryTransferInByInstanceIdRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *QueryTransferInByInstanceIdRequest) GetLang() *string {
	return s.Lang
}

func (s *QueryTransferInByInstanceIdRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *QueryTransferInByInstanceIdRequest) SetInstanceId(v string) *QueryTransferInByInstanceIdRequest {
	s.InstanceId = &v
	return s
}

func (s *QueryTransferInByInstanceIdRequest) SetLang(v string) *QueryTransferInByInstanceIdRequest {
	s.Lang = &v
	return s
}

func (s *QueryTransferInByInstanceIdRequest) SetUserClientIp(v string) *QueryTransferInByInstanceIdRequest {
	s.UserClientIp = &v
	return s
}

func (s *QueryTransferInByInstanceIdRequest) Validate() error {
	return dara.Validate(s)
}
