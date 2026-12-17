// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUpdateAppDatabaseRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BatchUpdateAppDatabaseRecordsResponseBody
	GetCode() *string
	SetData(v *BatchUpdateAppDatabaseRecordsResponseBodyData) *BatchUpdateAppDatabaseRecordsResponseBody
	GetData() *BatchUpdateAppDatabaseRecordsResponseBodyData
	SetMessage(v string) *BatchUpdateAppDatabaseRecordsResponseBody
	GetMessage() *string
	SetRequestId(v string) *BatchUpdateAppDatabaseRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchUpdateAppDatabaseRecordsResponseBody
	GetSuccess() *bool
}

type BatchUpdateAppDatabaseRecordsResponseBody struct {
	// The error code returned when the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The results of the batch update of site content records.
	Data *BatchUpdateAppDatabaseRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// You do not have permissions to access the target site
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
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

func (s BatchUpdateAppDatabaseRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchUpdateAppDatabaseRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) GetData() *BatchUpdateAppDatabaseRecordsResponseBodyData {
	return s.Data
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) SetCode(v string) *BatchUpdateAppDatabaseRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) SetData(v *BatchUpdateAppDatabaseRecordsResponseBodyData) *BatchUpdateAppDatabaseRecordsResponseBody {
	s.Data = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) SetMessage(v string) *BatchUpdateAppDatabaseRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) SetRequestId(v string) *BatchUpdateAppDatabaseRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) SetSuccess(v bool) *BatchUpdateAppDatabaseRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchUpdateAppDatabaseRecordsResponseBodyData struct {
	// The number of records that were successfully updated.
	//
	// example:
	//
	// 1
	AffectedCount *int32 `json:"AffectedCount,omitempty" xml:"AffectedCount,omitempty"`
	// The list of records that failed to update, including the original sequence number, record identifier, and failure cause.
	FailedItems []map[string]interface{} `json:"FailedItems,omitempty" xml:"FailedItems,omitempty" type:"Repeated"`
	// The UUIDs of the records that were successfully updated.
	UpdatedIds []*string `json:"UpdatedIds,omitempty" xml:"UpdatedIds,omitempty" type:"Repeated"`
}

func (s BatchUpdateAppDatabaseRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s BatchUpdateAppDatabaseRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *BatchUpdateAppDatabaseRecordsResponseBodyData) GetAffectedCount() *int32 {
	return s.AffectedCount
}

func (s *BatchUpdateAppDatabaseRecordsResponseBodyData) GetFailedItems() []map[string]interface{} {
	return s.FailedItems
}

func (s *BatchUpdateAppDatabaseRecordsResponseBodyData) GetUpdatedIds() []*string {
	return s.UpdatedIds
}

func (s *BatchUpdateAppDatabaseRecordsResponseBodyData) SetAffectedCount(v int32) *BatchUpdateAppDatabaseRecordsResponseBodyData {
	s.AffectedCount = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponseBodyData) SetFailedItems(v []map[string]interface{}) *BatchUpdateAppDatabaseRecordsResponseBodyData {
	s.FailedItems = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponseBodyData) SetUpdatedIds(v []*string) *BatchUpdateAppDatabaseRecordsResponseBodyData {
	s.UpdatedIds = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
