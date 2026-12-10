// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendCcoSmartCallOperateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallId(v string) *SendCcoSmartCallOperateRequest
	GetCallId() *string
	SetCommand(v string) *SendCcoSmartCallOperateRequest
	GetCommand() *string
	SetOwnerId(v int64) *SendCcoSmartCallOperateRequest
	GetOwnerId() *int64
	SetParam(v string) *SendCcoSmartCallOperateRequest
	GetParam() *string
	SetProdCode(v string) *SendCcoSmartCallOperateRequest
	GetProdCode() *string
	SetResourceOwnerAccount(v string) *SendCcoSmartCallOperateRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SendCcoSmartCallOperateRequest
	GetResourceOwnerId() *int64
}

type SendCcoSmartCallOperateRequest struct {
	// The unique receipt ID of the call. You can obtain this ID from the response of the [SendCcoSmartCall](https://api.aliyun.com/document/aiccs/2019-10-15/SendCcoSmartCall) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 116012854210^102814279****
	CallId *string `json:"CallId,omitempty" xml:"CallId,omitempty"`
	// The action to be initiated by the called number during the intelligent outbound call.
	//
	// > Currently, only the **parallelBridge*	- value is supported, which specifies that the called number is bridged with a call center agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// parallelBridge
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	OwnerId *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The extension field.
	//
	// example:
	//
	// Param
	Param *string `json:"Param,omitempty" xml:"Param,omitempty"`
	// The product name. Default value: **aiccs**.
	//
	// example:
	//
	// aiccs
	ProdCode             *string `json:"ProdCode,omitempty" xml:"ProdCode,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s SendCcoSmartCallOperateRequest) String() string {
	return dara.Prettify(s)
}

func (s SendCcoSmartCallOperateRequest) GoString() string {
	return s.String()
}

func (s *SendCcoSmartCallOperateRequest) GetCallId() *string {
	return s.CallId
}

func (s *SendCcoSmartCallOperateRequest) GetCommand() *string {
	return s.Command
}

func (s *SendCcoSmartCallOperateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SendCcoSmartCallOperateRequest) GetParam() *string {
	return s.Param
}

func (s *SendCcoSmartCallOperateRequest) GetProdCode() *string {
	return s.ProdCode
}

func (s *SendCcoSmartCallOperateRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SendCcoSmartCallOperateRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SendCcoSmartCallOperateRequest) SetCallId(v string) *SendCcoSmartCallOperateRequest {
	s.CallId = &v
	return s
}

func (s *SendCcoSmartCallOperateRequest) SetCommand(v string) *SendCcoSmartCallOperateRequest {
	s.Command = &v
	return s
}

func (s *SendCcoSmartCallOperateRequest) SetOwnerId(v int64) *SendCcoSmartCallOperateRequest {
	s.OwnerId = &v
	return s
}

func (s *SendCcoSmartCallOperateRequest) SetParam(v string) *SendCcoSmartCallOperateRequest {
	s.Param = &v
	return s
}

func (s *SendCcoSmartCallOperateRequest) SetProdCode(v string) *SendCcoSmartCallOperateRequest {
	s.ProdCode = &v
	return s
}

func (s *SendCcoSmartCallOperateRequest) SetResourceOwnerAccount(v string) *SendCcoSmartCallOperateRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SendCcoSmartCallOperateRequest) SetResourceOwnerId(v int64) *SendCcoSmartCallOperateRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SendCcoSmartCallOperateRequest) Validate() error {
	return dara.Validate(s)
}
