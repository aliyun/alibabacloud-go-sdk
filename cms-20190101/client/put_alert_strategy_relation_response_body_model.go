// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutAlertStrategyRelationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *PutAlertStrategyRelationResponseBody
	GetCode() *string
	SetData(v string) *PutAlertStrategyRelationResponseBody
	GetData() *string
	SetMessage(v string) *PutAlertStrategyRelationResponseBody
	GetMessage() *string
	SetRequestId(v string) *PutAlertStrategyRelationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *PutAlertStrategyRelationResponseBody
	GetSuccess() *bool
}

type PutAlertStrategyRelationResponseBody struct {
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// example:
	//
	// 1234567890123456
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// example:
	//
	// request_fail
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// example:
	//
	// E41B6F7C-0A39-45C8-B2F4-118D90F3157C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s PutAlertStrategyRelationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PutAlertStrategyRelationResponseBody) GoString() string {
	return s.String()
}

func (s *PutAlertStrategyRelationResponseBody) GetCode() *string {
	return s.Code
}

func (s *PutAlertStrategyRelationResponseBody) GetData() *string {
	return s.Data
}

func (s *PutAlertStrategyRelationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *PutAlertStrategyRelationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PutAlertStrategyRelationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *PutAlertStrategyRelationResponseBody) SetCode(v string) *PutAlertStrategyRelationResponseBody {
	s.Code = &v
	return s
}

func (s *PutAlertStrategyRelationResponseBody) SetData(v string) *PutAlertStrategyRelationResponseBody {
	s.Data = &v
	return s
}

func (s *PutAlertStrategyRelationResponseBody) SetMessage(v string) *PutAlertStrategyRelationResponseBody {
	s.Message = &v
	return s
}

func (s *PutAlertStrategyRelationResponseBody) SetRequestId(v string) *PutAlertStrategyRelationResponseBody {
	s.RequestId = &v
	return s
}

func (s *PutAlertStrategyRelationResponseBody) SetSuccess(v bool) *PutAlertStrategyRelationResponseBody {
	s.Success = &v
	return s
}

func (s *PutAlertStrategyRelationResponseBody) Validate() error {
	return dara.Validate(s)
}
