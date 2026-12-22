// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPausePhysicalNodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *PausePhysicalNodeResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *PausePhysicalNodeResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *PausePhysicalNodeResponseBody
	GetMessage() *string
	SetNodeOperateResultList(v []*PausePhysicalNodeResponseBodyNodeOperateResultList) *PausePhysicalNodeResponseBody
	GetNodeOperateResultList() []*PausePhysicalNodeResponseBodyNodeOperateResultList
	SetRequestId(v string) *PausePhysicalNodeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *PausePhysicalNodeResponseBody
	GetSuccess() *bool
}

type PausePhysicalNodeResponseBody struct {
	// The error code. A value of OK indicates that the request is normal.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code returned by the backend.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The results of the node scheduling pause operations.
	NodeOperateResultList []*PausePhysicalNodeResponseBodyNodeOperateResultList `json:"NodeOperateResultList,omitempty" xml:"NodeOperateResultList,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s PausePhysicalNodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PausePhysicalNodeResponseBody) GoString() string {
	return s.String()
}

func (s *PausePhysicalNodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *PausePhysicalNodeResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *PausePhysicalNodeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *PausePhysicalNodeResponseBody) GetNodeOperateResultList() []*PausePhysicalNodeResponseBodyNodeOperateResultList {
	return s.NodeOperateResultList
}

func (s *PausePhysicalNodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PausePhysicalNodeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *PausePhysicalNodeResponseBody) SetCode(v string) *PausePhysicalNodeResponseBody {
	s.Code = &v
	return s
}

func (s *PausePhysicalNodeResponseBody) SetHttpStatusCode(v int32) *PausePhysicalNodeResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *PausePhysicalNodeResponseBody) SetMessage(v string) *PausePhysicalNodeResponseBody {
	s.Message = &v
	return s
}

func (s *PausePhysicalNodeResponseBody) SetNodeOperateResultList(v []*PausePhysicalNodeResponseBodyNodeOperateResultList) *PausePhysicalNodeResponseBody {
	s.NodeOperateResultList = v
	return s
}

func (s *PausePhysicalNodeResponseBody) SetRequestId(v string) *PausePhysicalNodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *PausePhysicalNodeResponseBody) SetSuccess(v bool) *PausePhysicalNodeResponseBody {
	s.Success = &v
	return s
}

func (s *PausePhysicalNodeResponseBody) Validate() error {
	if s.NodeOperateResultList != nil {
		for _, item := range s.NodeOperateResultList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type PausePhysicalNodeResponseBodyNodeOperateResultList struct {
	// The error message returned when the operation fails.
	//
	// example:
	//
	// Failed to pause node scheduling
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The node ID.
	//
	// example:
	//
	// n_123456
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The operation result.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s PausePhysicalNodeResponseBodyNodeOperateResultList) String() string {
	return dara.Prettify(s)
}

func (s PausePhysicalNodeResponseBodyNodeOperateResultList) GoString() string {
	return s.String()
}

func (s *PausePhysicalNodeResponseBodyNodeOperateResultList) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *PausePhysicalNodeResponseBodyNodeOperateResultList) GetNodeId() *string {
	return s.NodeId
}

func (s *PausePhysicalNodeResponseBodyNodeOperateResultList) GetStatus() *string {
	return s.Status
}

func (s *PausePhysicalNodeResponseBodyNodeOperateResultList) SetErrorMessage(v string) *PausePhysicalNodeResponseBodyNodeOperateResultList {
	s.ErrorMessage = &v
	return s
}

func (s *PausePhysicalNodeResponseBodyNodeOperateResultList) SetNodeId(v string) *PausePhysicalNodeResponseBodyNodeOperateResultList {
	s.NodeId = &v
	return s
}

func (s *PausePhysicalNodeResponseBodyNodeOperateResultList) SetStatus(v string) *PausePhysicalNodeResponseBodyNodeOperateResultList {
	s.Status = &v
	return s
}

func (s *PausePhysicalNodeResponseBodyNodeOperateResultList) Validate() error {
	return dara.Validate(s)
}
