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
	// The error code returned when the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The result of creating the site content record.
	Data *CreateAppDatabaseRecordResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// No permission to access the target site
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 2BF206B1-8ACB-48D1-9578-3BEF56881FC9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. For batch operations, you must also check the processing result of each record.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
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
	// Indicates whether a new record was created.
	//
	// example:
	//
	// true
	Created *bool `json:"Created,omitempty" xml:"Created,omitempty"`
	// The record returned by this operation. The fields depend on the target table.
	//
	// example:
	//
	// {"id":"c45ac3e8-e885-4b8f-91c9-b5b9a3103c21","title":"Recycled paper bag","slug":"paper-bag","status":"draft","revision":3}
	Record map[string]interface{} `json:"Record,omitempty" xml:"Record,omitempty"`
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
