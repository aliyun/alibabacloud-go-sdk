// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeSitePairsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeSitePairsResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeSitePairsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeSitePairsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeSitePairsResponseBody
	GetRequestId() *string
	SetSitePairs(v *DescribeSitePairsResponseBodySitePairs) *DescribeSitePairsResponseBody
	GetSitePairs() *DescribeSitePairsResponseBodySitePairs
	SetSuccess(v bool) *DescribeSitePairsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeSitePairsResponseBody
	GetTotalCount() *int32
}

type DescribeSitePairsResponseBody struct {
	// Status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Current page number.
	//
	// example:
	//
	// 5
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// Number of entries per page for paged query. Default value is 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Request ID
	//
	// example:
	//
	// 24CFBF97-EAD7-5D53-8D50-7F9E9D20C3A3
	RequestId *string                                 `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	SitePairs *DescribeSitePairsResponseBodySitePairs `json:"SitePairs,omitempty" xml:"SitePairs,omitempty" type:"Struct"`
	// Indicates whether the operation succeeded.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// Total quantity.
	//
	// example:
	//
	// 28
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeSitePairsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSitePairsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeSitePairsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeSitePairsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeSitePairsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSitePairsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSitePairsResponseBody) GetSitePairs() *DescribeSitePairsResponseBodySitePairs {
	return s.SitePairs
}

func (s *DescribeSitePairsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeSitePairsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeSitePairsResponseBody) SetCode(v string) *DescribeSitePairsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeSitePairsResponseBody) SetMessage(v string) *DescribeSitePairsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeSitePairsResponseBody) SetPageNumber(v int32) *DescribeSitePairsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeSitePairsResponseBody) SetPageSize(v int32) *DescribeSitePairsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeSitePairsResponseBody) SetRequestId(v string) *DescribeSitePairsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSitePairsResponseBody) SetSitePairs(v *DescribeSitePairsResponseBodySitePairs) *DescribeSitePairsResponseBody {
	s.SitePairs = v
	return s
}

func (s *DescribeSitePairsResponseBody) SetSuccess(v bool) *DescribeSitePairsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSitePairsResponseBody) SetTotalCount(v int32) *DescribeSitePairsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeSitePairsResponseBody) Validate() error {
	if s.SitePairs != nil {
		if err := s.SitePairs.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSitePairsResponseBodySitePairs struct {
	SitePair []*DescribeSitePairsResponseBodySitePairsSitePair `json:"sitePair,omitempty" xml:"sitePair,omitempty" type:"Repeated"`
}

func (s DescribeSitePairsResponseBodySitePairs) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairsResponseBodySitePairs) GoString() string {
	return s.String()
}

func (s *DescribeSitePairsResponseBodySitePairs) GetSitePair() []*DescribeSitePairsResponseBodySitePairsSitePair {
	return s.SitePair
}

func (s *DescribeSitePairsResponseBodySitePairs) SetSitePair(v []*DescribeSitePairsResponseBodySitePairsSitePair) *DescribeSitePairsResponseBodySitePairs {
	s.SitePair = v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairs) Validate() error {
	if s.SitePair != nil {
		for _, item := range s.SitePair {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSitePairsResponseBodySitePairsSitePair struct {
	CloudSiteName         *string                                                              `json:"CloudSiteName,omitempty" xml:"CloudSiteName,omitempty"`
	CreatedTime           *int64                                                               `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	LocalSiteName         *string                                                              `json:"LocalSiteName,omitempty" xml:"LocalSiteName,omitempty"`
	PrimarySiteId         *string                                                              `json:"PrimarySiteId,omitempty" xml:"PrimarySiteId,omitempty"`
	PrimarySiteName       *string                                                              `json:"PrimarySiteName,omitempty" xml:"PrimarySiteName,omitempty"`
	ReplicationStatistics *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics `json:"ReplicationStatistics,omitempty" xml:"ReplicationStatistics,omitempty" type:"Struct"`
	SecondarySiteId       *string                                                              `json:"SecondarySiteId,omitempty" xml:"SecondarySiteId,omitempty"`
	SecondarySiteName     *string                                                              `json:"SecondarySiteName,omitempty" xml:"SecondarySiteName,omitempty"`
	ServerCount           *int32                                                               `json:"ServerCount,omitempty" xml:"ServerCount,omitempty"`
	SitePairId            *string                                                              `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	SitePairType          *string                                                              `json:"SitePairType,omitempty" xml:"SitePairType,omitempty"`
	Version               *string                                                              `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s DescribeSitePairsResponseBodySitePairsSitePair) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairsResponseBodySitePairsSitePair) GoString() string {
	return s.String()
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetCloudSiteName() *string {
	return s.CloudSiteName
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetLocalSiteName() *string {
	return s.LocalSiteName
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetPrimarySiteId() *string {
	return s.PrimarySiteId
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetPrimarySiteName() *string {
	return s.PrimarySiteName
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetReplicationStatistics() *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics {
	return s.ReplicationStatistics
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetSecondarySiteId() *string {
	return s.SecondarySiteId
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetSecondarySiteName() *string {
	return s.SecondarySiteName
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetServerCount() *int32 {
	return s.ServerCount
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetSitePairType() *string {
	return s.SitePairType
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) GetVersion() *string {
	return s.Version
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetCloudSiteName(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.CloudSiteName = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetCreatedTime(v int64) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.CreatedTime = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetLocalSiteName(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.LocalSiteName = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetPrimarySiteId(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.PrimarySiteId = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetPrimarySiteName(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.PrimarySiteName = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetReplicationStatistics(v *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.ReplicationStatistics = v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetSecondarySiteId(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.SecondarySiteId = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetSecondarySiteName(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.SecondarySiteName = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetServerCount(v int32) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.ServerCount = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetSitePairId(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.SitePairId = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetSitePairType(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.SitePairType = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) SetVersion(v string) *DescribeSitePairsResponseBodySitePairsSitePair {
	s.Version = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePair) Validate() error {
	if s.ReplicationStatistics != nil {
		if err := s.ReplicationStatistics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics struct {
	Critical      *int64 `json:"Critical,omitempty" xml:"Critical,omitempty"`
	Healthy       *int64 `json:"Healthy,omitempty" xml:"Healthy,omitempty"`
	NotApplicable *int64 `json:"NotApplicable,omitempty" xml:"NotApplicable,omitempty"`
	Warning       *int64 `json:"Warning,omitempty" xml:"Warning,omitempty"`
}

func (s DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) GoString() string {
	return s.String()
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) GetCritical() *int64 {
	return s.Critical
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) GetHealthy() *int64 {
	return s.Healthy
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) GetNotApplicable() *int64 {
	return s.NotApplicable
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) GetWarning() *int64 {
	return s.Warning
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) SetCritical(v int64) *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics {
	s.Critical = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) SetHealthy(v int64) *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics {
	s.Healthy = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) SetNotApplicable(v int64) *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics {
	s.NotApplicable = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) SetWarning(v int64) *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics {
	s.Warning = &v
	return s
}

func (s *DescribeSitePairsResponseBodySitePairsSitePairReplicationStatistics) Validate() error {
	return dara.Validate(s)
}
