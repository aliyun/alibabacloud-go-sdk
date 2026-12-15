// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingsStatisticsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFindingsStatistics(v *GetFindingsStatisticsResponseBodyFindingsStatistics) *GetFindingsStatisticsResponseBody
	GetFindingsStatistics() *GetFindingsStatisticsResponseBodyFindingsStatistics
	SetLastUpdatedTime(v string) *GetFindingsStatisticsResponseBody
	GetLastUpdatedTime() *string
	SetRequestId(v string) *GetFindingsStatisticsResponseBody
	GetRequestId() *string
}

type GetFindingsStatisticsResponseBody struct {
	// The statistics details of the findings.
	FindingsStatistics *GetFindingsStatisticsResponseBodyFindingsStatistics `json:"FindingsStatistics,omitempty" xml:"FindingsStatistics,omitempty" type:"Struct"`
	// The last update time of the statistics. The time is in ISO 8601 format and in the UTC time zone.
	//
	// example:
	//
	// 2024-03-01T10:00:00Z
	LastUpdatedTime *string `json:"LastUpdatedTime,omitempty" xml:"LastUpdatedTime,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetFindingsStatisticsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetFindingsStatisticsResponseBody) GoString() string {
	return s.String()
}

func (s *GetFindingsStatisticsResponseBody) GetFindingsStatistics() *GetFindingsStatisticsResponseBodyFindingsStatistics {
	return s.FindingsStatistics
}

func (s *GetFindingsStatisticsResponseBody) GetLastUpdatedTime() *string {
	return s.LastUpdatedTime
}

func (s *GetFindingsStatisticsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetFindingsStatisticsResponseBody) SetFindingsStatistics(v *GetFindingsStatisticsResponseBodyFindingsStatistics) *GetFindingsStatisticsResponseBody {
	s.FindingsStatistics = v
	return s
}

func (s *GetFindingsStatisticsResponseBody) SetLastUpdatedTime(v string) *GetFindingsStatisticsResponseBody {
	s.LastUpdatedTime = &v
	return s
}

func (s *GetFindingsStatisticsResponseBody) SetRequestId(v string) *GetFindingsStatisticsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetFindingsStatisticsResponseBody) Validate() error {
	if s.FindingsStatistics != nil {
		if err := s.FindingsStatistics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingsStatisticsResponseBodyFindingsStatistics struct {
	// The statistics information of analysis results for the ExternalAccess analyzer.
	ExternalAccessFindingsStatistics *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics `json:"ExternalAccessFindingsStatistics,omitempty" xml:"ExternalAccessFindingsStatistics,omitempty" type:"Struct"`
	// The statistics information of analysis results for the OverPrivileged analyzer.
	OverPrivilegedFindingsStatistics *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics `json:"OverPrivilegedFindingsStatistics,omitempty" xml:"OverPrivilegedFindingsStatistics,omitempty" type:"Struct"`
}

func (s GetFindingsStatisticsResponseBodyFindingsStatistics) String() string {
	return dara.Prettify(s)
}

func (s GetFindingsStatisticsResponseBodyFindingsStatistics) GoString() string {
	return s.String()
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatistics) GetExternalAccessFindingsStatistics() *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics {
	return s.ExternalAccessFindingsStatistics
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatistics) GetOverPrivilegedFindingsStatistics() *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics {
	return s.OverPrivilegedFindingsStatistics
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatistics) SetExternalAccessFindingsStatistics(v *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) *GetFindingsStatisticsResponseBodyFindingsStatistics {
	s.ExternalAccessFindingsStatistics = v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatistics) SetOverPrivilegedFindingsStatistics(v *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) *GetFindingsStatisticsResponseBodyFindingsStatistics {
	s.OverPrivilegedFindingsStatistics = v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatistics) Validate() error {
	if s.ExternalAccessFindingsStatistics != nil {
		if err := s.ExternalAccessFindingsStatistics.Validate(); err != nil {
			return err
		}
	}
	if s.OverPrivilegedFindingsStatistics != nil {
		if err := s.OverPrivilegedFindingsStatistics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics struct {
	// The statistics information of analysis results for each resource type.
	//
	// example:
	//
	// {"ACS::RAM::Role":{"TotalActiveCrossAccount":10,"TotalActivePublic":5}}
	ResourceTypeStatistics map[string]*FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue `json:"ResourceTypeStatistics,omitempty" xml:"ResourceTypeStatistics,omitempty"`
	// The total number of active findings.
	//
	// example:
	//
	// 100
	TotalActiveFindings *int64 `json:"TotalActiveFindings,omitempty" xml:"TotalActiveFindings,omitempty"`
	// The total number of archived findings.
	//
	// example:
	//
	// 50
	TotalArchivedFindings *int64 `json:"TotalArchivedFindings,omitempty" xml:"TotalArchivedFindings,omitempty"`
	// The total number of resolved findings.
	//
	// example:
	//
	// 400
	TotalResolvedFindings *int64 `json:"TotalResolvedFindings,omitempty" xml:"TotalResolvedFindings,omitempty"`
}

func (s GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) String() string {
	return dara.Prettify(s)
}

func (s GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) GoString() string {
	return s.String()
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) GetResourceTypeStatistics() map[string]*FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue {
	return s.ResourceTypeStatistics
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) GetTotalActiveFindings() *int64 {
	return s.TotalActiveFindings
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) GetTotalArchivedFindings() *int64 {
	return s.TotalArchivedFindings
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) GetTotalResolvedFindings() *int64 {
	return s.TotalResolvedFindings
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) SetResourceTypeStatistics(v map[string]*FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue) *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics {
	s.ResourceTypeStatistics = v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) SetTotalActiveFindings(v int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics {
	s.TotalActiveFindings = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) SetTotalArchivedFindings(v int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics {
	s.TotalArchivedFindings = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) SetTotalResolvedFindings(v int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics {
	s.TotalResolvedFindings = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsExternalAccessFindingsStatistics) Validate() error {
	return dara.Validate(s)
}

type GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics struct {
	// The list of over-privileged finding types and their counts.
	OverPrivilegedTypeStatistics []*GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics `json:"OverPrivilegedTypeStatistics,omitempty" xml:"OverPrivilegedTypeStatistics,omitempty" type:"Repeated"`
	// The information about the top 10 Alibaba Cloud accounts with the most active findings. This parameter is returned only when the scope is set to RD. If the scope is set to Account, an empty value is returned.
	TopAccounts []*GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts `json:"TopAccounts,omitempty" xml:"TopAccounts,omitempty" type:"Repeated"`
	// The total number of active findings.
	//
	// example:
	//
	// 100
	TotalActiveFindings *int64 `json:"TotalActiveFindings,omitempty" xml:"TotalActiveFindings,omitempty"`
	// The total number of archived findings.
	//
	// example:
	//
	// 50
	TotalArchivedFindings *int64 `json:"TotalArchivedFindings,omitempty" xml:"TotalArchivedFindings,omitempty"`
	// The total number of resolved findings.
	//
	// example:
	//
	// 400
	TotalResolvedFindings *int64 `json:"TotalResolvedFindings,omitempty" xml:"TotalResolvedFindings,omitempty"`
}

func (s GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) String() string {
	return dara.Prettify(s)
}

func (s GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) GoString() string {
	return s.String()
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) GetOverPrivilegedTypeStatistics() []*GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics {
	return s.OverPrivilegedTypeStatistics
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) GetTopAccounts() []*GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts {
	return s.TopAccounts
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) GetTotalActiveFindings() *int64 {
	return s.TotalActiveFindings
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) GetTotalArchivedFindings() *int64 {
	return s.TotalArchivedFindings
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) GetTotalResolvedFindings() *int64 {
	return s.TotalResolvedFindings
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) SetOverPrivilegedTypeStatistics(v []*GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics {
	s.OverPrivilegedTypeStatistics = v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) SetTopAccounts(v []*GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics {
	s.TopAccounts = v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) SetTotalActiveFindings(v int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics {
	s.TotalActiveFindings = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) SetTotalArchivedFindings(v int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics {
	s.TotalArchivedFindings = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) SetTotalResolvedFindings(v int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics {
	s.TotalResolvedFindings = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatistics) Validate() error {
	if s.OverPrivilegedTypeStatistics != nil {
		for _, item := range s.OverPrivilegedTypeStatistics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TopAccounts != nil {
		for _, item := range s.TopAccounts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics struct {
	// The number of active findings for the type.
	//
	// example:
	//
	// 10
	ActiveFindingsCount *int64 `json:"ActiveFindingsCount,omitempty" xml:"ActiveFindingsCount,omitempty"`
	// The over-privileged finding type.
	//
	// example:
	//
	// SuperUser
	OverPrivilegedType *string `json:"OverPrivilegedType,omitempty" xml:"OverPrivilegedType,omitempty"`
}

func (s GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics) String() string {
	return dara.Prettify(s)
}

func (s GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics) GoString() string {
	return s.String()
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics) GetActiveFindingsCount() *int64 {
	return s.ActiveFindingsCount
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics) GetOverPrivilegedType() *string {
	return s.OverPrivilegedType
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics) SetActiveFindingsCount(v int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics {
	s.ActiveFindingsCount = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics) SetOverPrivilegedType(v string) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics {
	s.OverPrivilegedType = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsOverPrivilegedTypeStatistics) Validate() error {
	return dara.Validate(s)
}

type GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts struct {
	// The ID of the Alibaba Cloud account.
	//
	// example:
	//
	// 123456789012345
	AccountId *string `json:"AccountId,omitempty" xml:"AccountId,omitempty"`
	// The number of active findings for the account.
	//
	// example:
	//
	// 30
	ActiveFindingsCount *int64 `json:"ActiveFindingsCount,omitempty" xml:"ActiveFindingsCount,omitempty"`
	// The number of active findings for each finding type.
	//
	// example:
	//
	// {"SuperUser":10,"SuperRole":3}
	Details map[string]*int64 `json:"Details,omitempty" xml:"Details,omitempty"`
}

func (s GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) String() string {
	return dara.Prettify(s)
}

func (s GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) GoString() string {
	return s.String()
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) GetAccountId() *string {
	return s.AccountId
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) GetActiveFindingsCount() *int64 {
	return s.ActiveFindingsCount
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) GetDetails() map[string]*int64 {
	return s.Details
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) SetAccountId(v string) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts {
	s.AccountId = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) SetActiveFindingsCount(v int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts {
	s.ActiveFindingsCount = &v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) SetDetails(v map[string]*int64) *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts {
	s.Details = v
	return s
}

func (s *GetFindingsStatisticsResponseBodyFindingsStatisticsOverPrivilegedFindingsStatisticsTopAccounts) Validate() error {
	return dara.Validate(s)
}
