// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoClusterInfoResponseBodyData) *GetAutoClusterInfoResponseBody
	GetData() *GetAutoClusterInfoResponseBodyData
	SetErrorCode(v string) *GetAutoClusterInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoClusterInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoClusterInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoClusterInfoResponseBody
	GetRequestId() *string
}

type GetAutoClusterInfoResponseBody struct {
	// The result of querying the actual benefits of automatic clustering for the table.
	Data *GetAutoClusterInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. You can provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAutoClusterInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoClusterInfoResponseBody) GetData() *GetAutoClusterInfoResponseBodyData {
	return s.Data
}

func (s *GetAutoClusterInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoClusterInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoClusterInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoClusterInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoClusterInfoResponseBody) SetData(v *GetAutoClusterInfoResponseBodyData) *GetAutoClusterInfoResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoClusterInfoResponseBody) SetErrorCode(v string) *GetAutoClusterInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoClusterInfoResponseBody) SetErrorMsg(v string) *GetAutoClusterInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoClusterInfoResponseBody) SetHttpCode(v int32) *GetAutoClusterInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoClusterInfoResponseBody) SetRequestId(v string) *GetAutoClusterInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoClusterInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoClusterInfoResponseBodyData struct {
	// The number of jobs that benefited from automatic clustering in the benefit statistics.
	//
	// example:
	//
	// 12
	BenefitJobCount *int32 `json:"benefitJobCount,omitempty" xml:"benefitJobCount,omitempty"`
	// The number of buckets in the cluster.
	//
	// example:
	//
	// 32
	BucketNum *int64 `json:"bucketNum,omitempty" xml:"bucketNum,omitempty"`
	// The list of cluster key column names.
	//
	// example:
	//
	// ["customer_id"]
	ClusterKey []*string `json:"clusterKey,omitempty" xml:"clusterKey,omitempty" type:"Repeated"`
	// The clustering type. For example, hash indicates hash clustering.
	//
	// example:
	//
	// hash
	ClusterType *string `json:"clusterType,omitempty" xml:"clusterType,omitempty"`
	// The date when the clustering configuration of the table was last adjusted, in the yyyyMMdd format.
	//
	// example:
	//
	// 20251123
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 2.5
	IncreasedWriteCu *float64 `json:"increasedWriteCu,omitempty" xml:"increasedWriteCu,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 4.5
	IncreasedWriteShuffle *float64 `json:"increasedWriteShuffle,omitempty" xml:"increasedWriteShuffle,omitempty"`
	// The name of the partition column.
	//
	// example:
	//
	// ds
	Partition *string `json:"partition,omitempty" xml:"partition,omitempty"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// analytics_prod
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it.
	ReadInstanceList []*string `json:"readInstanceList,omitempty" xml:"readInstanceList,omitempty" type:"Repeated"`
	// The amount of computing resources saved by automatic clustering, in CU hours.
	//
	// example:
	//
	// 12.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 12.5
	SavedReadCu *float64 `json:"savedReadCu,omitempty" xml:"savedReadCu,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 35.5
	SavedReadShuffle *float64 `json:"savedReadShuffle,omitempty" xml:"savedReadShuffle,omitempty"`
	// The volume of shuffle data saved by automatic clustering, in GB.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 15.5
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The list of sort key column names within the cluster.
	SortKey []*string `json:"sortKey,omitempty" xml:"sortKey,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 64
	SuggestBucketNum *int64 `json:"suggestBucketNum,omitempty" xml:"suggestBucketNum,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it.
	SuggestClusterKey []*string `json:"suggestClusterKey,omitempty" xml:"suggestClusterKey,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// hash
	SuggestClusterType *string `json:"suggestClusterType,omitempty" xml:"suggestClusterType,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it.
	SuggestSortKey []*string `json:"suggestSortKey,omitempty" xml:"suggestSortKey,omitempty" type:"Repeated"`
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it.
	WriteInstanceList []*string `json:"writeInstanceList,omitempty" xml:"writeInstanceList,omitempty" type:"Repeated"`
}

func (s GetAutoClusterInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoClusterInfoResponseBodyData) GetBenefitJobCount() *int32 {
	return s.BenefitJobCount
}

func (s *GetAutoClusterInfoResponseBodyData) GetBucketNum() *int64 {
	return s.BucketNum
}

func (s *GetAutoClusterInfoResponseBodyData) GetClusterKey() []*string {
	return s.ClusterKey
}

func (s *GetAutoClusterInfoResponseBodyData) GetClusterType() *string {
	return s.ClusterType
}

func (s *GetAutoClusterInfoResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetAutoClusterInfoResponseBodyData) GetIncreasedWriteCu() *float64 {
	return s.IncreasedWriteCu
}

func (s *GetAutoClusterInfoResponseBodyData) GetIncreasedWriteShuffle() *float64 {
	return s.IncreasedWriteShuffle
}

func (s *GetAutoClusterInfoResponseBodyData) GetPartition() *string {
	return s.Partition
}

func (s *GetAutoClusterInfoResponseBodyData) GetProject() *string {
	return s.Project
}

func (s *GetAutoClusterInfoResponseBodyData) GetReadInstanceList() []*string {
	return s.ReadInstanceList
}

func (s *GetAutoClusterInfoResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetAutoClusterInfoResponseBodyData) GetSavedReadCu() *float64 {
	return s.SavedReadCu
}

func (s *GetAutoClusterInfoResponseBodyData) GetSavedReadShuffle() *float64 {
	return s.SavedReadShuffle
}

func (s *GetAutoClusterInfoResponseBodyData) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *GetAutoClusterInfoResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetAutoClusterInfoResponseBodyData) GetSchema() *string {
	return s.Schema
}

func (s *GetAutoClusterInfoResponseBodyData) GetSortKey() []*string {
	return s.SortKey
}

func (s *GetAutoClusterInfoResponseBodyData) GetSuggestBucketNum() *int64 {
	return s.SuggestBucketNum
}

func (s *GetAutoClusterInfoResponseBodyData) GetSuggestClusterKey() []*string {
	return s.SuggestClusterKey
}

func (s *GetAutoClusterInfoResponseBodyData) GetSuggestClusterType() *string {
	return s.SuggestClusterType
}

func (s *GetAutoClusterInfoResponseBodyData) GetSuggestSortKey() []*string {
	return s.SuggestSortKey
}

func (s *GetAutoClusterInfoResponseBodyData) GetTable() *string {
	return s.Table
}

func (s *GetAutoClusterInfoResponseBodyData) GetWriteInstanceList() []*string {
	return s.WriteInstanceList
}

func (s *GetAutoClusterInfoResponseBodyData) SetBenefitJobCount(v int32) *GetAutoClusterInfoResponseBodyData {
	s.BenefitJobCount = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetBucketNum(v int64) *GetAutoClusterInfoResponseBodyData {
	s.BucketNum = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetClusterKey(v []*string) *GetAutoClusterInfoResponseBodyData {
	s.ClusterKey = v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetClusterType(v string) *GetAutoClusterInfoResponseBodyData {
	s.ClusterType = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetDate(v string) *GetAutoClusterInfoResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetIncreasedWriteCu(v float64) *GetAutoClusterInfoResponseBodyData {
	s.IncreasedWriteCu = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetIncreasedWriteShuffle(v float64) *GetAutoClusterInfoResponseBodyData {
	s.IncreasedWriteShuffle = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetPartition(v string) *GetAutoClusterInfoResponseBodyData {
	s.Partition = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetProject(v string) *GetAutoClusterInfoResponseBodyData {
	s.Project = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetReadInstanceList(v []*string) *GetAutoClusterInfoResponseBodyData {
	s.ReadInstanceList = v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSavedCu(v float64) *GetAutoClusterInfoResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSavedReadCu(v float64) *GetAutoClusterInfoResponseBodyData {
	s.SavedReadCu = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSavedReadShuffle(v float64) *GetAutoClusterInfoResponseBodyData {
	s.SavedReadShuffle = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSavedShuffle(v float64) *GetAutoClusterInfoResponseBodyData {
	s.SavedShuffle = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSavedTime(v float64) *GetAutoClusterInfoResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSchema(v string) *GetAutoClusterInfoResponseBodyData {
	s.Schema = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSortKey(v []*string) *GetAutoClusterInfoResponseBodyData {
	s.SortKey = v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSuggestBucketNum(v int64) *GetAutoClusterInfoResponseBodyData {
	s.SuggestBucketNum = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSuggestClusterKey(v []*string) *GetAutoClusterInfoResponseBodyData {
	s.SuggestClusterKey = v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSuggestClusterType(v string) *GetAutoClusterInfoResponseBodyData {
	s.SuggestClusterType = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetSuggestSortKey(v []*string) *GetAutoClusterInfoResponseBodyData {
	s.SuggestSortKey = v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetTable(v string) *GetAutoClusterInfoResponseBodyData {
	s.Table = &v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) SetWriteInstanceList(v []*string) *GetAutoClusterInfoResponseBodyData {
	s.WriteInstanceList = v
	return s
}

func (s *GetAutoClusterInfoResponseBodyData) Validate() error {
	return dara.Validate(s)
}
