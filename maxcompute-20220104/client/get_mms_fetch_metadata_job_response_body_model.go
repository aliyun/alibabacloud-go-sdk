// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMmsFetchMetadataJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMmsFetchMetadataJobResponseBodyData) *GetMmsFetchMetadataJobResponseBody
	GetData() *GetMmsFetchMetadataJobResponseBodyData
	SetRequestId(v string) *GetMmsFetchMetadataJobResponseBody
	GetRequestId() *string
}

type GetMmsFetchMetadataJobResponseBody struct {
	// The returned data.
	Data *GetMmsFetchMetadataJobResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 5CA6292A-E301-5CD8-B4E2-AF060F99147B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetMmsFetchMetadataJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMmsFetchMetadataJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetMmsFetchMetadataJobResponseBody) GetData() *GetMmsFetchMetadataJobResponseBodyData {
	return s.Data
}

func (s *GetMmsFetchMetadataJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMmsFetchMetadataJobResponseBody) SetData(v *GetMmsFetchMetadataJobResponseBodyData) *GetMmsFetchMetadataJobResponseBody {
	s.Data = v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBody) SetRequestId(v string) *GetMmsFetchMetadataJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMmsFetchMetadataJobResponseBodyData struct {
	// The time when the metadata synchronization ended. The format is YYYY-MM-DD HH:mm:ss, and the time zone is the same as the default time zone of the JVM in the server runtime environment.
	//
	// example:
	//
	// 2024-12-16 19:10:07
	EndTime *string `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The error message.
	//
	// example:
	//
	// unexpected exception
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The ID of the asynchronous task.
	//
	// example:
	//
	// 1000002
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// The metadata synchronization progress. Valid values: 1 to 10000.
	//
	// example:
	//
	// 5000
	Progress *float32 `json:"progress,omitempty" xml:"progress,omitempty"`
	// The metadata synchronization result.
	//
	// example:
	//
	// {"databases":5,"tables":75,"partitions":215}
	Result *string `json:"result,omitempty" xml:"result,omitempty"`
	// The data source ID.
	//
	// example:
	//
	// 2000015
	SourceId *int64 `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The time when the metadata synchronization started. The format is YYYY-MM-DD HH:mm:ss, and the time zone is the same as the default time zone of the JVM in the server runtime environment.
	//
	// example:
	//
	// 2024-12-16 19:09:37
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The status of the asynchronous node for metadata synchronization.
	//
	// example:
	//
	// SCAN_DOING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetMmsFetchMetadataJobResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMmsFetchMetadataJobResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMmsFetchMetadataJobResponseBodyData) GetEndTime() *string {
	return s.EndTime
}

func (s *GetMmsFetchMetadataJobResponseBodyData) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetMmsFetchMetadataJobResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetMmsFetchMetadataJobResponseBodyData) GetProgress() *float32 {
	return s.Progress
}

func (s *GetMmsFetchMetadataJobResponseBodyData) GetResult() *string {
	return s.Result
}

func (s *GetMmsFetchMetadataJobResponseBodyData) GetSourceId() *int64 {
	return s.SourceId
}

func (s *GetMmsFetchMetadataJobResponseBodyData) GetStartTime() *string {
	return s.StartTime
}

func (s *GetMmsFetchMetadataJobResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetMmsFetchMetadataJobResponseBodyData) SetEndTime(v string) *GetMmsFetchMetadataJobResponseBodyData {
	s.EndTime = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBodyData) SetErrorMsg(v string) *GetMmsFetchMetadataJobResponseBodyData {
	s.ErrorMsg = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBodyData) SetId(v int64) *GetMmsFetchMetadataJobResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBodyData) SetProgress(v float32) *GetMmsFetchMetadataJobResponseBodyData {
	s.Progress = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBodyData) SetResult(v string) *GetMmsFetchMetadataJobResponseBodyData {
	s.Result = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBodyData) SetSourceId(v int64) *GetMmsFetchMetadataJobResponseBodyData {
	s.SourceId = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBodyData) SetStartTime(v string) *GetMmsFetchMetadataJobResponseBodyData {
	s.StartTime = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBodyData) SetStatus(v string) *GetMmsFetchMetadataJobResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetMmsFetchMetadataJobResponseBodyData) Validate() error {
	return dara.Validate(s)
}
