// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterSuggestionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoClusterSuggestionResponseBodyData) *GetAutoClusterSuggestionResponseBody
	GetData() *GetAutoClusterSuggestionResponseBodyData
	SetErrorCode(v string) *GetAutoClusterSuggestionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoClusterSuggestionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoClusterSuggestionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoClusterSuggestionResponseBody
	GetRequestId() *string
}

type GetAutoClusterSuggestionResponseBody struct {
	// The result of querying automatic clustering recommendations for the table.
	Data *GetAutoClusterSuggestionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetAutoClusterSuggestionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterSuggestionResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoClusterSuggestionResponseBody) GetData() *GetAutoClusterSuggestionResponseBodyData {
	return s.Data
}

func (s *GetAutoClusterSuggestionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoClusterSuggestionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoClusterSuggestionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoClusterSuggestionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoClusterSuggestionResponseBody) SetData(v *GetAutoClusterSuggestionResponseBodyData) *GetAutoClusterSuggestionResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoClusterSuggestionResponseBody) SetErrorCode(v string) *GetAutoClusterSuggestionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBody) SetErrorMsg(v string) *GetAutoClusterSuggestionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBody) SetHttpCode(v int32) *GetAutoClusterSuggestionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBody) SetRequestId(v string) *GetAutoClusterSuggestionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoClusterSuggestionResponseBodyData struct {
	// The table modification SQL statement used to apply the recommendation.
	//
	// example:
	//
	// ALTER TABLE order_detail CLUSTERED BY (customer_id) SORTED BY (customer_id) INTO 32 BUCKETS;
	AlterTableSql *string `json:"alterTableSql,omitempty" xml:"alterTableSql,omitempty"`
	// Specifies whether the current table configuration is consistent with the recommendation. The clustering type, number of buckets, cluster key, and sort key are compared.
	Applied *bool `json:"applied,omitempty" xml:"applied,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is only used to illustrate the data type.
	//
	// example:
	//
	// 24
	BenefitJobCount *int32 `json:"benefitJobCount,omitempty" xml:"benefitJobCount,omitempty"`
	// The number of buckets in the cluster.
	//
	// example:
	//
	// 32
	BucketNum *int64 `json:"bucketNum,omitempty" xml:"bucketNum,omitempty"`
	// The list of cluster key column names.
	ClusterKey []*string `json:"clusterKey,omitempty" xml:"clusterKey,omitempty" type:"Repeated"`
	// The clustering type. For example, hash indicates hash clustering.
	//
	// example:
	//
	// hash
	ClusterType *string `json:"clusterType,omitempty" xml:"clusterType,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is only used to illustrate the data type.
	//
	// example:
	//
	// 2.5
	IncreasedWriteCu *float64 `json:"increasedWriteCu,omitempty" xml:"increasedWriteCu,omitempty"`
	// The estimated amount of write shuffle data increased after the recommendation is applied, in GB.
	//
	// example:
	//
	// 0.75
	IncreasedWriteShuffle *float64 `json:"increasedWriteShuffle,omitempty" xml:"increasedWriteShuffle,omitempty"`
	// The names of the partition columns of the table. Multiple column names are separated by commas.
	//
	// example:
	//
	// ds,region
	Partition *string `json:"partition,omitempty" xml:"partition,omitempty"`
	// The list of table partitions involved in the recommendation analysis.
	PartitionScanList []*string `json:"partitionScanList,omitempty" xml:"partitionScanList,omitempty" type:"Repeated"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// analytics_prod
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The list of read job instance IDs associated with the evaluation of this recommendation.
	ReadInstanceList []*string `json:"readInstanceList,omitempty" xml:"readInstanceList,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is only used to illustrate the data type.
	//
	// example:
	//
	// 8.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is only used to illustrate the data type.
	//
	// example:
	//
	// 12.5
	SavedReadCu *float64 `json:"savedReadCu,omitempty" xml:"savedReadCu,omitempty"`
	// The estimated amount of read shuffle data saved after the recommendation is applied, in GB.
	//
	// example:
	//
	// 10.5
	SavedReadShuffle *float64 `json:"savedReadShuffle,omitempty" xml:"savedReadShuffle,omitempty"`
	// The estimated net amount of shuffle data saved, in GB. This is calculated by subtracting the increased write shuffle data from the saved read shuffle data.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is only used to illustrate the data type.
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
	// The list of sort column names within the cluster.
	SortKey []*string `json:"sortKey,omitempty" xml:"sortKey,omitempty" type:"Repeated"`
	// The recommended number of buckets in the cluster.
	//
	// example:
	//
	// 32
	SuggestBucketNum *int64 `json:"suggestBucketNum,omitempty" xml:"suggestBucketNum,omitempty"`
	// The list of recommended cluster key column names.
	SuggestClusterKey []*string `json:"suggestClusterKey,omitempty" xml:"suggestClusterKey,omitempty" type:"Repeated"`
	// The recommended clustering type. hash indicates hash clustering.
	//
	// example:
	//
	// hash
	SuggestClusterType *string `json:"suggestClusterType,omitempty" xml:"suggestClusterType,omitempty"`
	// The list of recommended sort column names within the cluster.
	SuggestSortKey []*string `json:"suggestSortKey,omitempty" xml:"suggestSortKey,omitempty" type:"Repeated"`
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// The list of write job instance IDs associated with the evaluation of this recommendation.
	WriteInstanceList []*string `json:"writeInstanceList,omitempty" xml:"writeInstanceList,omitempty" type:"Repeated"`
}

func (s GetAutoClusterSuggestionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterSuggestionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetAlterTableSql() *string {
	return s.AlterTableSql
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetApplied() *bool {
	return s.Applied
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetBenefitJobCount() *int32 {
	return s.BenefitJobCount
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetBucketNum() *int64 {
	return s.BucketNum
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetClusterKey() []*string {
	return s.ClusterKey
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetClusterType() *string {
	return s.ClusterType
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetIncreasedWriteCu() *float64 {
	return s.IncreasedWriteCu
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetIncreasedWriteShuffle() *float64 {
	return s.IncreasedWriteShuffle
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetPartition() *string {
	return s.Partition
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetPartitionScanList() []*string {
	return s.PartitionScanList
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetProject() *string {
	return s.Project
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetReadInstanceList() []*string {
	return s.ReadInstanceList
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSavedReadCu() *float64 {
	return s.SavedReadCu
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSavedReadShuffle() *float64 {
	return s.SavedReadShuffle
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSchema() *string {
	return s.Schema
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSortKey() []*string {
	return s.SortKey
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSuggestBucketNum() *int64 {
	return s.SuggestBucketNum
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSuggestClusterKey() []*string {
	return s.SuggestClusterKey
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSuggestClusterType() *string {
	return s.SuggestClusterType
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetSuggestSortKey() []*string {
	return s.SuggestSortKey
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetTable() *string {
	return s.Table
}

func (s *GetAutoClusterSuggestionResponseBodyData) GetWriteInstanceList() []*string {
	return s.WriteInstanceList
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetAlterTableSql(v string) *GetAutoClusterSuggestionResponseBodyData {
	s.AlterTableSql = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetApplied(v bool) *GetAutoClusterSuggestionResponseBodyData {
	s.Applied = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetBenefitJobCount(v int32) *GetAutoClusterSuggestionResponseBodyData {
	s.BenefitJobCount = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetBucketNum(v int64) *GetAutoClusterSuggestionResponseBodyData {
	s.BucketNum = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetClusterKey(v []*string) *GetAutoClusterSuggestionResponseBodyData {
	s.ClusterKey = v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetClusterType(v string) *GetAutoClusterSuggestionResponseBodyData {
	s.ClusterType = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetIncreasedWriteCu(v float64) *GetAutoClusterSuggestionResponseBodyData {
	s.IncreasedWriteCu = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetIncreasedWriteShuffle(v float64) *GetAutoClusterSuggestionResponseBodyData {
	s.IncreasedWriteShuffle = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetPartition(v string) *GetAutoClusterSuggestionResponseBodyData {
	s.Partition = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetPartitionScanList(v []*string) *GetAutoClusterSuggestionResponseBodyData {
	s.PartitionScanList = v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetProject(v string) *GetAutoClusterSuggestionResponseBodyData {
	s.Project = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetReadInstanceList(v []*string) *GetAutoClusterSuggestionResponseBodyData {
	s.ReadInstanceList = v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSavedCu(v float64) *GetAutoClusterSuggestionResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSavedReadCu(v float64) *GetAutoClusterSuggestionResponseBodyData {
	s.SavedReadCu = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSavedReadShuffle(v float64) *GetAutoClusterSuggestionResponseBodyData {
	s.SavedReadShuffle = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSavedShuffle(v float64) *GetAutoClusterSuggestionResponseBodyData {
	s.SavedShuffle = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSavedTime(v float64) *GetAutoClusterSuggestionResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSchema(v string) *GetAutoClusterSuggestionResponseBodyData {
	s.Schema = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSortKey(v []*string) *GetAutoClusterSuggestionResponseBodyData {
	s.SortKey = v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSuggestBucketNum(v int64) *GetAutoClusterSuggestionResponseBodyData {
	s.SuggestBucketNum = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSuggestClusterKey(v []*string) *GetAutoClusterSuggestionResponseBodyData {
	s.SuggestClusterKey = v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSuggestClusterType(v string) *GetAutoClusterSuggestionResponseBodyData {
	s.SuggestClusterType = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetSuggestSortKey(v []*string) *GetAutoClusterSuggestionResponseBodyData {
	s.SuggestSortKey = v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetTable(v string) *GetAutoClusterSuggestionResponseBodyData {
	s.Table = &v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) SetWriteInstanceList(v []*string) *GetAutoClusterSuggestionResponseBodyData {
	s.WriteInstanceList = v
	return s
}

func (s *GetAutoClusterSuggestionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
