// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAppDatabaseRecordResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateAppDatabaseRecordResponseBody
	GetCode() *string
	SetData(v *CreateAppDatabaseRecordResponseBodyData) *CreateAppDatabaseRecordResponseBody
	GetData() *CreateAppDatabaseRecordResponseBodyData
	SetMessage(v string) *CreateAppDatabaseRecordResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateAppDatabaseRecordResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateAppDatabaseRecordResponseBody
	GetSuccess() *bool
}

type CreateAppDatabaseRecordResponseBody struct {
	Code      *string                                  `json:"Code,omitempty" xml:"Code,omitempty"`
	Data      *CreateAppDatabaseRecordResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Message   *string                                  `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                  `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                    `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateAppDatabaseRecordResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAppDatabaseRecordResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAppDatabaseRecordResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateAppDatabaseRecordResponseBody) GetData() *CreateAppDatabaseRecordResponseBodyData {
	return s.Data
}

func (s *CreateAppDatabaseRecordResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateAppDatabaseRecordResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAppDatabaseRecordResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateAppDatabaseRecordResponseBody) SetCode(v string) *CreateAppDatabaseRecordResponseBody {
	s.Code = &v
	return s
}

func (s *CreateAppDatabaseRecordResponseBody) SetData(v *CreateAppDatabaseRecordResponseBodyData) *CreateAppDatabaseRecordResponseBody {
	s.Data = v
	return s
}

func (s *CreateAppDatabaseRecordResponseBody) SetMessage(v string) *CreateAppDatabaseRecordResponseBody {
	s.Message = &v
	return s
}

func (s *CreateAppDatabaseRecordResponseBody) SetRequestId(v string) *CreateAppDatabaseRecordResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAppDatabaseRecordResponseBody) SetSuccess(v bool) *CreateAppDatabaseRecordResponseBody {
	s.Success = &v
	return s
}

func (s *CreateAppDatabaseRecordResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAppDatabaseRecordResponseBodyData struct {
	Created *bool                  `json:"Created,omitempty" xml:"Created,omitempty"`
	Record  map[string]interface{} `json:"Record,omitempty" xml:"Record,omitempty"`
}

func (s CreateAppDatabaseRecordResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAppDatabaseRecordResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAppDatabaseRecordResponseBodyData) GetCreated() *bool {
	return s.Created
}

func (s *CreateAppDatabaseRecordResponseBodyData) GetRecord() map[string]interface{} {
	return s.Record
}

func (s *CreateAppDatabaseRecordResponseBodyData) SetCreated(v bool) *CreateAppDatabaseRecordResponseBodyData {
	s.Created = &v
	return s
}

func (s *CreateAppDatabaseRecordResponseBodyData) SetRecord(v map[string]interface{}) *CreateAppDatabaseRecordResponseBodyData {
	s.Record = v
	return s
}

func (s *CreateAppDatabaseRecordResponseBodyData) Validate() error {
	return dara.Validate(s)
}
