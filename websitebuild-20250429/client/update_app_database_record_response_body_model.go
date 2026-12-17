// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAppDatabaseRecordResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateAppDatabaseRecordResponseBody
	GetCode() *string
	SetData(v *UpdateAppDatabaseRecordResponseBodyData) *UpdateAppDatabaseRecordResponseBody
	GetData() *UpdateAppDatabaseRecordResponseBodyData
	SetMessage(v string) *UpdateAppDatabaseRecordResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateAppDatabaseRecordResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateAppDatabaseRecordResponseBody
	GetSuccess() *bool
}

type UpdateAppDatabaseRecordResponseBody struct {
	// The error code returned if the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The result of updating the site content record.
	Data *UpdateAppDatabaseRecordResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message returned if the request fails.
	//
	// example:
	//
	// You are not authorized to access the destination site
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

func (s UpdateAppDatabaseRecordResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppDatabaseRecordResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAppDatabaseRecordResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateAppDatabaseRecordResponseBody) GetData() *UpdateAppDatabaseRecordResponseBodyData {
	return s.Data
}

func (s *UpdateAppDatabaseRecordResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateAppDatabaseRecordResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAppDatabaseRecordResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateAppDatabaseRecordResponseBody) SetCode(v string) *UpdateAppDatabaseRecordResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateAppDatabaseRecordResponseBody) SetData(v *UpdateAppDatabaseRecordResponseBodyData) *UpdateAppDatabaseRecordResponseBody {
	s.Data = v
	return s
}

func (s *UpdateAppDatabaseRecordResponseBody) SetMessage(v string) *UpdateAppDatabaseRecordResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateAppDatabaseRecordResponseBody) SetRequestId(v string) *UpdateAppDatabaseRecordResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAppDatabaseRecordResponseBody) SetSuccess(v bool) *UpdateAppDatabaseRecordResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateAppDatabaseRecordResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAppDatabaseRecordResponseBodyData struct {
	// The record returned by the operation. The fields depend on the destination table.
	//
	// example:
	//
	// {"id":"c45ac3e8-e885-4b8f-91c9-b5b9a3103c21","title":"Recycled paper bags","slug":"paper-bag","status":"draft","revision":3}
	Record map[string]interface{} `json:"Record,omitempty" xml:"Record,omitempty"`
	// Indicates whether the record was updated by the request.
	//
	// example:
	//
	// true
	Updated *bool `json:"Updated,omitempty" xml:"Updated,omitempty"`
}

func (s UpdateAppDatabaseRecordResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateAppDatabaseRecordResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateAppDatabaseRecordResponseBodyData) GetRecord() map[string]interface{} {
	return s.Record
}

func (s *UpdateAppDatabaseRecordResponseBodyData) GetUpdated() *bool {
	return s.Updated
}

func (s *UpdateAppDatabaseRecordResponseBodyData) SetRecord(v map[string]interface{}) *UpdateAppDatabaseRecordResponseBodyData {
	s.Record = v
	return s
}

func (s *UpdateAppDatabaseRecordResponseBodyData) SetUpdated(v bool) *UpdateAppDatabaseRecordResponseBodyData {
	s.Updated = &v
	return s
}

func (s *UpdateAppDatabaseRecordResponseBodyData) Validate() error {
	return dara.Validate(s)
}
