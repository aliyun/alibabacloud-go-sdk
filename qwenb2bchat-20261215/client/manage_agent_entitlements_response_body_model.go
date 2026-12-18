// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iManageAgentEntitlementsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEdition(v string) *ManageAgentEntitlementsResponseBody
	GetEdition() *string
	SetEffective(v bool) *ManageAgentEntitlementsResponseBody
	GetEffective() *bool
	SetError(v *ManageAgentEntitlementsResponseBodyError) *ManageAgentEntitlementsResponseBody
	GetError() *ManageAgentEntitlementsResponseBodyError
	SetStatus(v string) *ManageAgentEntitlementsResponseBody
	GetStatus() *string
}

type ManageAgentEntitlementsResponseBody struct {
	// 当前权益版本，NONE 表示没有当前版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// BASIC
	Edition *string `json:"edition,omitempty" xml:"edition,omitempty"`
	// 当前权益是否可用。
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Effective *bool `json:"effective,omitempty" xml:"effective,omitempty"`
	// 失败时返回错误码、说明和请求关联号。
	Error *ManageAgentEntitlementsResponseBodyError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// 当前权益状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ManageAgentEntitlementsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ManageAgentEntitlementsResponseBody) GoString() string {
	return s.String()
}

func (s *ManageAgentEntitlementsResponseBody) GetEdition() *string {
	return s.Edition
}

func (s *ManageAgentEntitlementsResponseBody) GetEffective() *bool {
	return s.Effective
}

func (s *ManageAgentEntitlementsResponseBody) GetError() *ManageAgentEntitlementsResponseBodyError {
	return s.Error
}

func (s *ManageAgentEntitlementsResponseBody) GetStatus() *string {
	return s.Status
}

func (s *ManageAgentEntitlementsResponseBody) SetEdition(v string) *ManageAgentEntitlementsResponseBody {
	s.Edition = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBody) SetEffective(v bool) *ManageAgentEntitlementsResponseBody {
	s.Effective = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBody) SetError(v *ManageAgentEntitlementsResponseBodyError) *ManageAgentEntitlementsResponseBody {
	s.Error = v
	return s
}

func (s *ManageAgentEntitlementsResponseBody) SetStatus(v string) *ManageAgentEntitlementsResponseBody {
	s.Status = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBody) Validate() error {
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ManageAgentEntitlementsResponseBodyError struct {
	// 可供程序识别的错误码。
	//
	// This parameter is required.
	//
	// example:
	//
	// INVALID_REQUEST
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 可读的错误说明。
	//
	// This parameter is required.
	//
	// example:
	//
	// invalid request
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// 用于排查的请求关联号。
	//
	// This parameter is required.
	//
	// example:
	//
	// entitlement-query-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ManageAgentEntitlementsResponseBodyError) String() string {
	return dara.Prettify(s)
}

func (s ManageAgentEntitlementsResponseBodyError) GoString() string {
	return s.String()
}

func (s *ManageAgentEntitlementsResponseBodyError) GetCode() *string {
	return s.Code
}

func (s *ManageAgentEntitlementsResponseBodyError) GetMessage() *string {
	return s.Message
}

func (s *ManageAgentEntitlementsResponseBodyError) GetRequestId() *string {
	return s.RequestId
}

func (s *ManageAgentEntitlementsResponseBodyError) SetCode(v string) *ManageAgentEntitlementsResponseBodyError {
	s.Code = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBodyError) SetMessage(v string) *ManageAgentEntitlementsResponseBodyError {
	s.Message = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBodyError) SetRequestId(v string) *ManageAgentEntitlementsResponseBodyError {
	s.RequestId = &v
	return s
}

func (s *ManageAgentEntitlementsResponseBodyError) Validate() error {
	return dara.Validate(s)
}
