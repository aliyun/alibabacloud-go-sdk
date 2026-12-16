// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppDatabaseRecordResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetAppDatabaseRecordResponseBody
	GetCode() *string
	SetData(v *GetAppDatabaseRecordResponseBodyData) *GetAppDatabaseRecordResponseBody
	GetData() *GetAppDatabaseRecordResponseBodyData
	SetMessage(v string) *GetAppDatabaseRecordResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetAppDatabaseRecordResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAppDatabaseRecordResponseBody
	GetSuccess() *bool
}

type GetAppDatabaseRecordResponseBody struct {
	// The error code returned when the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The result of querying a single site content record.
	Data *GetAppDatabaseRecordResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// No permissions to access the target site
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 2BF206B1-8ACB-48D1-9578-3BEF56881FC9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. For batch operations, you should also check the processing result of each record.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetAppDatabaseRecordResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAppDatabaseRecordResponseBody) GoString() string {
	return s.String()
}

func (s *GetAppDatabaseRecordResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetAppDatabaseRecordResponseBody) GetData() *GetAppDatabaseRecordResponseBodyData {
	return s.Data
}

func (s *GetAppDatabaseRecordResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetAppDatabaseRecordResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAppDatabaseRecordResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAppDatabaseRecordResponseBody) SetCode(v string) *GetAppDatabaseRecordResponseBody {
	s.Code = &v
	return s
}

func (s *GetAppDatabaseRecordResponseBody) SetData(v *GetAppDatabaseRecordResponseBodyData) *GetAppDatabaseRecordResponseBody {
	s.Data = v
	return s
}

func (s *GetAppDatabaseRecordResponseBody) SetMessage(v string) *GetAppDatabaseRecordResponseBody {
	s.Message = &v
	return s
}

func (s *GetAppDatabaseRecordResponseBody) SetRequestId(v string) *GetAppDatabaseRecordResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAppDatabaseRecordResponseBody) SetSuccess(v bool) *GetAppDatabaseRecordResponseBody {
	s.Success = &v
	return s
}

func (s *GetAppDatabaseRecordResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAppDatabaseRecordResponseBodyData struct {
	// The record returned by this operation. The fields depend on the target table.
	//
	// example:
	//
	// {"id":"c45ac3e8-e885-4b8f-91c9-b5b9a3103c21","title":"Recycled paper bag","slug":"paper-bag","status":"draft","revision":3}
	Record map[string]interface{} `json:"Record,omitempty" xml:"Record,omitempty"`
}

func (s GetAppDatabaseRecordResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAppDatabaseRecordResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAppDatabaseRecordResponseBodyData) GetRecord() map[string]interface{} {
	return s.Record
}

func (s *GetAppDatabaseRecordResponseBodyData) SetRecord(v map[string]interface{}) *GetAppDatabaseRecordResponseBodyData {
	s.Record = v
	return s
}

func (s *GetAppDatabaseRecordResponseBodyData) Validate() error {
	return dara.Validate(s)
}
