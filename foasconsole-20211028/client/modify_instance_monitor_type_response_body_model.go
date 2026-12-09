// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstanceMonitorTypeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *ModifyInstanceMonitorTypeResponseBody
	GetData() *string
	SetRequestId(v string) *ModifyInstanceMonitorTypeResponseBody
	GetRequestId() *string
	SetSuccess(v string) *ModifyInstanceMonitorTypeResponseBody
	GetSuccess() *string
}

type ModifyInstanceMonitorTypeResponseBody struct {
	// The request ID for updating the monitoring type.
	//
	// example:
	//
	// A1B2C3D4-E5F6-4718-9012-1234567890AB
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-4718-9012-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *string `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ModifyInstanceMonitorTypeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstanceMonitorTypeResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyInstanceMonitorTypeResponseBody) GetData() *string {
	return s.Data
}

func (s *ModifyInstanceMonitorTypeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyInstanceMonitorTypeResponseBody) GetSuccess() *string {
	return s.Success
}

func (s *ModifyInstanceMonitorTypeResponseBody) SetData(v string) *ModifyInstanceMonitorTypeResponseBody {
	s.Data = &v
	return s
}

func (s *ModifyInstanceMonitorTypeResponseBody) SetRequestId(v string) *ModifyInstanceMonitorTypeResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyInstanceMonitorTypeResponseBody) SetSuccess(v string) *ModifyInstanceMonitorTypeResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyInstanceMonitorTypeResponseBody) Validate() error {
	return dara.Validate(s)
}
