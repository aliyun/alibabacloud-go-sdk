// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSpeedResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetSpeedResponseBodyData) *GetSpeedResponseBody
	GetData() *GetSpeedResponseBodyData
	SetRequestId(v string) *GetSpeedResponseBody
	GetRequestId() *string
}

type GetSpeedResponseBody struct {
	// The migration speed statistics.
	Data *GetSpeedResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetSpeedResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSpeedResponseBody) GoString() string {
	return s.String()
}

func (s *GetSpeedResponseBody) GetData() *GetSpeedResponseBodyData {
	return s.Data
}

func (s *GetSpeedResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSpeedResponseBody) SetData(v *GetSpeedResponseBodyData) *GetSpeedResponseBody {
	s.Data = v
	return s
}

func (s *GetSpeedResponseBody) SetRequestId(v string) *GetSpeedResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSpeedResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSpeedResponseBodyData struct {
	// The list of statistics on the migration data volume for each data source.
	Detail []*GetSpeedResponseBodyDataDetail `json:"detail,omitempty" xml:"detail,omitempty" type:"Repeated"`
}

func (s GetSpeedResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetSpeedResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetSpeedResponseBodyData) GetDetail() []*GetSpeedResponseBodyDataDetail {
	return s.Detail
}

func (s *GetSpeedResponseBodyData) SetDetail(v []*GetSpeedResponseBodyDataDetail) *GetSpeedResponseBodyData {
	s.Detail = v
	return s
}

func (s *GetSpeedResponseBodyData) Validate() error {
	if s.Detail != nil {
		for _, item := range s.Detail {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSpeedResponseBodyDataDetail struct {
	// The data source ID.
	//
	// example:
	//
	// 123
	SourceId *int64 `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The data source name.
	//
	// example:
	//
	// source_demo
	SourceName *string `json:"sourceName,omitempty" xml:"sourceName,omitempty"`
	// The list of migration data volumes aggregated by the specified granularity for the data source.
	Value []*GetSpeedResponseBodyDataDetailValue `json:"value,omitempty" xml:"value,omitempty" type:"Repeated"`
}

func (s GetSpeedResponseBodyDataDetail) String() string {
	return dara.Prettify(s)
}

func (s GetSpeedResponseBodyDataDetail) GoString() string {
	return s.String()
}

func (s *GetSpeedResponseBodyDataDetail) GetSourceId() *int64 {
	return s.SourceId
}

func (s *GetSpeedResponseBodyDataDetail) GetSourceName() *string {
	return s.SourceName
}

func (s *GetSpeedResponseBodyDataDetail) GetValue() []*GetSpeedResponseBodyDataDetailValue {
	return s.Value
}

func (s *GetSpeedResponseBodyDataDetail) SetSourceId(v int64) *GetSpeedResponseBodyDataDetail {
	s.SourceId = &v
	return s
}

func (s *GetSpeedResponseBodyDataDetail) SetSourceName(v string) *GetSpeedResponseBodyDataDetail {
	s.SourceName = &v
	return s
}

func (s *GetSpeedResponseBodyDataDetail) SetValue(v []*GetSpeedResponseBodyDataDetailValue) *GetSpeedResponseBodyDataDetail {
	s.Value = v
	return s
}

func (s *GetSpeedResponseBodyDataDetail) Validate() error {
	if s.Value != nil {
		for _, item := range s.Value {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSpeedResponseBodyDataDetailValue struct {
	// The actual data volume read for completed migration tasks, in bytes.
	//
	// example:
	//
	// 1048576000
	ReadSize *int64 `json:"readSize,omitempty" xml:"readSize,omitempty"`
	// The planned data volume of completed migration tasks, in bytes.
	//
	// example:
	//
	// 1073741824
	Size *int64 `json:"size,omitempty" xml:"size,omitempty"`
	// The statistical time. The format is yyyy-MM-dd when statistics are collected by day, and yyyy-MM-dd\"T\"HH when statistics are collected by hour.
	//
	// example:
	//
	// 2025-01-01
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
}

func (s GetSpeedResponseBodyDataDetailValue) String() string {
	return dara.Prettify(s)
}

func (s GetSpeedResponseBodyDataDetailValue) GoString() string {
	return s.String()
}

func (s *GetSpeedResponseBodyDataDetailValue) GetReadSize() *int64 {
	return s.ReadSize
}

func (s *GetSpeedResponseBodyDataDetailValue) GetSize() *int64 {
	return s.Size
}

func (s *GetSpeedResponseBodyDataDetailValue) GetTime() *string {
	return s.Time
}

func (s *GetSpeedResponseBodyDataDetailValue) SetReadSize(v int64) *GetSpeedResponseBodyDataDetailValue {
	s.ReadSize = &v
	return s
}

func (s *GetSpeedResponseBodyDataDetailValue) SetSize(v int64) *GetSpeedResponseBodyDataDetailValue {
	s.Size = &v
	return s
}

func (s *GetSpeedResponseBodyDataDetailValue) SetTime(v string) *GetSpeedResponseBodyDataDetailValue {
	s.Time = &v
	return s
}

func (s *GetSpeedResponseBodyDataDetailValue) Validate() error {
	return dara.Validate(s)
}
