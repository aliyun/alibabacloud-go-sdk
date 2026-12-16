// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUpsertAppDatabaseRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BatchUpsertAppDatabaseRecordsResponseBody
	GetCode() *string
	SetData(v *BatchUpsertAppDatabaseRecordsResponseBodyData) *BatchUpsertAppDatabaseRecordsResponseBody
	GetData() *BatchUpsertAppDatabaseRecordsResponseBodyData
	SetMessage(v string) *BatchUpsertAppDatabaseRecordsResponseBody
	GetMessage() *string
	SetRequestId(v string) *BatchUpsertAppDatabaseRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchUpsertAppDatabaseRecordsResponseBody
	GetSuccess() *bool
}

type BatchUpsertAppDatabaseRecordsResponseBody struct {
	// The error code returned when the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The results of batch creating or updating site content records.
	Data *BatchUpsertAppDatabaseRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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
	// Indicates whether the request was successful. For batch operations, also check the processing result of each record.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s BatchUpsertAppDatabaseRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchUpsertAppDatabaseRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) GetData() *BatchUpsertAppDatabaseRecordsResponseBodyData {
	return s.Data
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) SetCode(v string) *BatchUpsertAppDatabaseRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) SetData(v *BatchUpsertAppDatabaseRecordsResponseBodyData) *BatchUpsertAppDatabaseRecordsResponseBody {
	s.Data = v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) SetMessage(v string) *BatchUpsertAppDatabaseRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) SetRequestId(v string) *BatchUpsertAppDatabaseRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) SetSuccess(v bool) *BatchUpsertAppDatabaseRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchUpsertAppDatabaseRecordsResponseBodyData struct {
	// The number of records that failed to be processed.
	//
	// example:
	//
	// 0
	FailedCount *int32 `json:"FailedCount,omitempty" xml:"FailedCount,omitempty"`
	// The processing results of individual records. Locate the input record by the original sequence number and determine whether it was successful based on the status.
	Results []map[string]interface{} `json:"Results,omitempty" xml:"Results,omitempty" type:"Repeated"`
	// The number of records skipped according to the processing strategy.
	//
	// example:
	//
	// 1
	SkippedCount *int32 `json:"SkippedCount,omitempty" xml:"SkippedCount,omitempty"`
	// The number of records that were successfully created or updated.
	//
	// example:
	//
	// 2
	SuccessCount *int32 `json:"SuccessCount,omitempty" xml:"SuccessCount,omitempty"`
	// The total number of records submitted in this batch.
	//
	// example:
	//
	// 3
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s BatchUpsertAppDatabaseRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s BatchUpsertAppDatabaseRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) GetResults() []map[string]interface{} {
	return s.Results
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) GetSkippedCount() *int32 {
	return s.SkippedCount
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) GetSuccessCount() *int32 {
	return s.SuccessCount
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) SetFailedCount(v int32) *BatchUpsertAppDatabaseRecordsResponseBodyData {
	s.FailedCount = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) SetResults(v []map[string]interface{}) *BatchUpsertAppDatabaseRecordsResponseBodyData {
	s.Results = v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) SetSkippedCount(v int32) *BatchUpsertAppDatabaseRecordsResponseBodyData {
	s.SkippedCount = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) SetSuccessCount(v int32) *BatchUpsertAppDatabaseRecordsResponseBodyData {
	s.SuccessCount = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) SetTotalCount(v int32) *BatchUpsertAppDatabaseRecordsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
