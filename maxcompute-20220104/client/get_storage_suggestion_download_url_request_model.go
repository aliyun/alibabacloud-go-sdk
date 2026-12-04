// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStorageSuggestionDownloadUrlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAscOrder(v bool) *GetStorageSuggestionDownloadUrlRequest
	GetAscOrder() *bool
	SetDayToLongTerm(v int32) *GetStorageSuggestionDownloadUrlRequest
	GetDayToLongTerm() *int32
	SetDayToLowFrequency(v int32) *GetStorageSuggestionDownloadUrlRequest
	GetDayToLowFrequency() *int32
	SetOrderColumn(v string) *GetStorageSuggestionDownloadUrlRequest
	GetOrderColumn() *string
	SetPartition(v string) *GetStorageSuggestionDownloadUrlRequest
	GetPartition() *string
	SetSchema(v string) *GetStorageSuggestionDownloadUrlRequest
	GetSchema() *string
	SetSuggestType(v string) *GetStorageSuggestionDownloadUrlRequest
	GetSuggestType() *string
	SetTable(v string) *GetStorageSuggestionDownloadUrlRequest
	GetTable() *string
	SetType(v string) *GetStorageSuggestionDownloadUrlRequest
	GetType() *string
	SetUseVpcEndpoint(v bool) *GetStorageSuggestionDownloadUrlRequest
	GetUseVpcEndpoint() *bool
}

type GetStorageSuggestionDownloadUrlRequest struct {
	// Specifies whether to sort the results in ascending order based on the specified field. Default value: false, which indicates descending order.
	AscOrder *bool `json:"ascOrder,omitempty" xml:"ascOrder,omitempty"`
	// The number of days of inactivity before data is transitioned to long-term storage. A value of -1 indicates that this rule is disabled. If both thresholds are set to -1, platform suggestions are exported.
	//
	// example:
	//
	// 180
	DayToLongTerm *int32 `json:"dayToLongTerm,omitempty" xml:"dayToLongTerm,omitempty"`
	// The number of days of inactivity before data is transitioned to low-frequency storage. A value of -1 indicates that this rule is disabled. If both rules are enabled, the long-term threshold must be greater than the low-frequency threshold.
	//
	// example:
	//
	// 30
	DayToLowFrequency *int32 `json:"dayToLowFrequency,omitempty" xml:"dayToLowFrequency,omitempty"`
	// The field used for sorting. Default value: savedPrice. Platform suggestions can be sorted by size, price, suggestedPrice, savedPrice, lastAccessTime, or createTime.
	//
	// example:
	//
	// savedPrice
	OrderColumn *string `json:"orderColumn,omitempty" xml:"orderColumn,omitempty"`
	// The prefix of the partition name or partition expression. If omitted, all partitions are queried.
	//
	// example:
	//
	// ds=20260101
	Partition *string `json:"partition,omitempty" xml:"partition,omitempty"`
	// The schema to which the table belongs. Default value: default.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The suggested storage type. Valid values: standard, lowfrequency, and longterm.
	//
	// example:
	//
	// lowfrequency
	SuggestType *string `json:"suggestType,omitempty" xml:"suggestType,omitempty"`
	// The prefix of the table name. If omitted, all tables are queried.
	//
	// example:
	//
	// sales
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
	// The current storage type. Valid values: standard, lowfrequency, and longterm.
	//
	// example:
	//
	// standard
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// Specifies whether to return an OSS download URL that uses a VPC endpoint. Default value: false.
	UseVpcEndpoint *bool `json:"useVpcEndpoint,omitempty" xml:"useVpcEndpoint,omitempty"`
}

func (s GetStorageSuggestionDownloadUrlRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStorageSuggestionDownloadUrlRequest) GoString() string {
	return s.String()
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetAscOrder() *bool {
	return s.AscOrder
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetDayToLongTerm() *int32 {
	return s.DayToLongTerm
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetDayToLowFrequency() *int32 {
	return s.DayToLowFrequency
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetPartition() *string {
	return s.Partition
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetSuggestType() *string {
	return s.SuggestType
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetTable() *string {
	return s.Table
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetType() *string {
	return s.Type
}

func (s *GetStorageSuggestionDownloadUrlRequest) GetUseVpcEndpoint() *bool {
	return s.UseVpcEndpoint
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetAscOrder(v bool) *GetStorageSuggestionDownloadUrlRequest {
	s.AscOrder = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetDayToLongTerm(v int32) *GetStorageSuggestionDownloadUrlRequest {
	s.DayToLongTerm = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetDayToLowFrequency(v int32) *GetStorageSuggestionDownloadUrlRequest {
	s.DayToLowFrequency = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetOrderColumn(v string) *GetStorageSuggestionDownloadUrlRequest {
	s.OrderColumn = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetPartition(v string) *GetStorageSuggestionDownloadUrlRequest {
	s.Partition = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetSchema(v string) *GetStorageSuggestionDownloadUrlRequest {
	s.Schema = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetSuggestType(v string) *GetStorageSuggestionDownloadUrlRequest {
	s.SuggestType = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetTable(v string) *GetStorageSuggestionDownloadUrlRequest {
	s.Table = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetType(v string) *GetStorageSuggestionDownloadUrlRequest {
	s.Type = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) SetUseVpcEndpoint(v bool) *GetStorageSuggestionDownloadUrlRequest {
	s.UseVpcEndpoint = &v
	return s
}

func (s *GetStorageSuggestionDownloadUrlRequest) Validate() error {
	return dara.Validate(s)
}
