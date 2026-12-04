// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCrossRegionReplicationTrendsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetCrossRegionReplicationTrendsResponseBodyData) *GetCrossRegionReplicationTrendsResponseBody
	GetData() *GetCrossRegionReplicationTrendsResponseBodyData
	SetErrorCode(v string) *GetCrossRegionReplicationTrendsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetCrossRegionReplicationTrendsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetCrossRegionReplicationTrendsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetCrossRegionReplicationTrendsResponseBody
	GetRequestId() *string
}

type GetCrossRegionReplicationTrendsResponseBody struct {
	// The query result, which contains a list of daily cross-region replication trends.
	Data *GetCrossRegionReplicationTrendsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails. If the date is not a valid yyyy-MM-dd date, ILLEGAL_ARGUMENT is returned.
	//
	// example:
	//
	// ILLEGAL_ARGUMENT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// startDate must be a valid date in yyyy-MM-dd format
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request. The value is 200 if the query is successful, or 400 if the date format is invalid.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can provide this value for troubleshooting.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetCrossRegionReplicationTrendsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCrossRegionReplicationTrendsResponseBody) GoString() string {
	return s.String()
}

func (s *GetCrossRegionReplicationTrendsResponseBody) GetData() *GetCrossRegionReplicationTrendsResponseBodyData {
	return s.Data
}

func (s *GetCrossRegionReplicationTrendsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetCrossRegionReplicationTrendsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetCrossRegionReplicationTrendsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetCrossRegionReplicationTrendsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCrossRegionReplicationTrendsResponseBody) SetData(v *GetCrossRegionReplicationTrendsResponseBodyData) *GetCrossRegionReplicationTrendsResponseBody {
	s.Data = v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBody) SetErrorCode(v string) *GetCrossRegionReplicationTrendsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBody) SetErrorMsg(v string) *GetCrossRegionReplicationTrendsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBody) SetHttpCode(v int32) *GetCrossRegionReplicationTrendsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBody) SetRequestId(v string) *GetCrossRegionReplicationTrendsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetCrossRegionReplicationTrendsResponseBodyData struct {
	// The list of cross-region replication trend records. If no matching replication tasks exist, the list is empty.
	CrossRegionReplicationTrends []*GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends `json:"crossRegionReplicationTrends,omitempty" xml:"crossRegionReplicationTrends,omitempty" type:"Repeated"`
}

func (s GetCrossRegionReplicationTrendsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetCrossRegionReplicationTrendsResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetCrossRegionReplicationTrendsResponseBodyData) GetCrossRegionReplicationTrends() []*GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends {
	return s.CrossRegionReplicationTrends
}

func (s *GetCrossRegionReplicationTrendsResponseBodyData) SetCrossRegionReplicationTrends(v []*GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) *GetCrossRegionReplicationTrendsResponseBodyData {
	s.CrossRegionReplicationTrends = v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBodyData) Validate() error {
	if s.CrossRegionReplicationTrends != nil {
		for _, item := range s.CrossRegionReplicationTrends {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends struct {
	// The statistical date to which the trend record belongs.
	//
	// example:
	//
	// 2026-12-04T00:00:00.000+08:00
	DateTime *string `json:"dateTime,omitempty" xml:"dateTime,omitempty"`
	// The name of the MaxCompute project that serves as the replication source.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The amount of replicated data in the backup region on the statistical date.
	//
	// example:
	//
	// 524288
	ReplicatedDataSize *int64 `json:"replicatedDataSize,omitempty" xml:"replicatedDataSize,omitempty"`
	// The cross-region replication traffic corresponding to the trend record. If no transmission record is matched for the day within the query range, 0 is returned.
	//
	// example:
	//
	// 131072
	ReplicationFlowSize *int64 `json:"replicationFlowSize,omitempty" xml:"replicationFlowSize,omitempty"`
	// The total data volume of the source project on the statistical date.
	//
	// example:
	//
	// 1048576
	TotalDataSize *int64 `json:"totalDataSize,omitempty" xml:"totalDataSize,omitempty"`
}

func (s GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) String() string {
	return dara.Prettify(s)
}

func (s GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) GoString() string {
	return s.String()
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) GetDateTime() *string {
	return s.DateTime
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) GetReplicatedDataSize() *int64 {
	return s.ReplicatedDataSize
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) GetReplicationFlowSize() *int64 {
	return s.ReplicationFlowSize
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) GetTotalDataSize() *int64 {
	return s.TotalDataSize
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) SetDateTime(v string) *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends {
	s.DateTime = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) SetProjectName(v string) *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends {
	s.ProjectName = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) SetReplicatedDataSize(v int64) *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends {
	s.ReplicatedDataSize = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) SetReplicationFlowSize(v int64) *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends {
	s.ReplicationFlowSize = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) SetTotalDataSize(v int64) *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends {
	s.TotalDataSize = &v
	return s
}

func (s *GetCrossRegionReplicationTrendsResponseBodyDataCrossRegionReplicationTrends) Validate() error {
	return dara.Validate(s)
}
