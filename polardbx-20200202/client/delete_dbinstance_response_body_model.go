// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDBInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DeleteDBInstanceResponseBodyData) *DeleteDBInstanceResponseBody
	GetData() *DeleteDBInstanceResponseBodyData
	SetRequestId(v string) *DeleteDBInstanceResponseBody
	GetRequestId() *string
}

type DeleteDBInstanceResponseBody struct {
	// The operation result.
	Data *DeleteDBInstanceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 9B2F3840-5C98-475C-B269-2D5C3A31797C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteDBInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDBInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDBInstanceResponseBody) GetData() *DeleteDBInstanceResponseBodyData {
	return s.Data
}

func (s *DeleteDBInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDBInstanceResponseBody) SetData(v *DeleteDBInstanceResponseBodyData) *DeleteDBInstanceResponseBody {
	s.Data = v
	return s
}

func (s *DeleteDBInstanceResponseBody) SetRequestId(v string) *DeleteDBInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDBInstanceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteDBInstanceResponseBodyData struct {
	// The ID of the submitted resource deletion task. This ID is used only to associate the task and does not indicate that the resource deletion is complete or that the billing contract is terminated.
	//
	// example:
	//
	// 3797497
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DeleteDBInstanceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteDBInstanceResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteDBInstanceResponseBodyData) GetTaskId() *int64 {
	return s.TaskId
}

func (s *DeleteDBInstanceResponseBodyData) SetTaskId(v int64) *DeleteDBInstanceResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *DeleteDBInstanceResponseBodyData) Validate() error {
	return dara.Validate(s)
}
