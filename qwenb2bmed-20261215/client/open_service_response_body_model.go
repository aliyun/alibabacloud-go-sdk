// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessKey(v string) *OpenServiceResponseBody
	GetAccessKey() *string
	SetOrderId(v string) *OpenServiceResponseBody
	GetOrderId() *string
	SetSecretKey(v string) *OpenServiceResponseBody
	GetSecretKey() *string
	SetSpInstanceId(v string) *OpenServiceResponseBody
	GetSpInstanceId() *string
	SetStatus(v string) *OpenServiceResponseBody
	GetStatus() *string
}

type OpenServiceResponseBody struct {
	// 业务 Access Key ID。调用本版本 OpenAPI 无需使用。仅在满足自助开通凭据交付条件时返回。
	//
	// example:
	//
	// <业务 Access Key ID>
	AccessKey *string `json:"accessKey,omitempty" xml:"accessKey,omitempty"`
	// 关联本次开通申请的订单 ID，存在时返回。
	//
	// example:
	//
	// 2000000000000001
	OrderId *string `json:"orderId,omitempty" xml:"orderId,omitempty"`
	// 业务接入密钥。请安全保存，切勿发给他人或写入日志。仅在满足自助开通凭据交付条件时返回。
	//
	// example:
	//
	// <业务签名密钥>
	SecretKey *string `json:"secretKey,omitempty" xml:"secretKey,omitempty"`
	// 服务实例 ID
	//
	// example:
	//
	// 1234567890123456
	SpInstanceId *string `json:"spInstanceId,omitempty" xml:"spInstanceId,omitempty"`
	// 调用成功时返回。OPENING 表示已受理，ALREADY_OPENED 表示已开通。请参见正文的状态说明。
	//
	// This parameter is required.
	//
	// example:
	//
	// OPENING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s OpenServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OpenServiceResponseBody) GoString() string {
	return s.String()
}

func (s *OpenServiceResponseBody) GetAccessKey() *string {
	return s.AccessKey
}

func (s *OpenServiceResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *OpenServiceResponseBody) GetSecretKey() *string {
	return s.SecretKey
}

func (s *OpenServiceResponseBody) GetSpInstanceId() *string {
	return s.SpInstanceId
}

func (s *OpenServiceResponseBody) GetStatus() *string {
	return s.Status
}

func (s *OpenServiceResponseBody) SetAccessKey(v string) *OpenServiceResponseBody {
	s.AccessKey = &v
	return s
}

func (s *OpenServiceResponseBody) SetOrderId(v string) *OpenServiceResponseBody {
	s.OrderId = &v
	return s
}

func (s *OpenServiceResponseBody) SetSecretKey(v string) *OpenServiceResponseBody {
	s.SecretKey = &v
	return s
}

func (s *OpenServiceResponseBody) SetSpInstanceId(v string) *OpenServiceResponseBody {
	s.SpInstanceId = &v
	return s
}

func (s *OpenServiceResponseBody) SetStatus(v string) *OpenServiceResponseBody {
	s.Status = &v
	return s
}

func (s *OpenServiceResponseBody) Validate() error {
	return dara.Validate(s)
}
