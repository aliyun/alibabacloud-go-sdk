// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue interface {
	dara.Model
	String() string
	GoString() string
	SetTotalActiveCrossAccount(v int64) *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue
	GetTotalActiveCrossAccount() *int64
	SetTotalActivePublic(v int64) *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue
	GetTotalActivePublic() *int64
}

type FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue struct {
	// The number of active findings with external access for the resource type.
	//
	// example:
	//
	// 10
	TotalActiveCrossAccount *int64 `json:"TotalActiveCrossAccount,omitempty" xml:"TotalActiveCrossAccount,omitempty"`
	// The number of active findings with public access for the resource type.
	//
	// example:
	//
	// 5
	TotalActivePublic *int64 `json:"TotalActivePublic,omitempty" xml:"TotalActivePublic,omitempty"`
}

func (s FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue) String() string {
	return dara.Prettify(s)
}

func (s FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue) GoString() string {
	return s.String()
}

func (s *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue) GetTotalActiveCrossAccount() *int64 {
	return s.TotalActiveCrossAccount
}

func (s *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue) GetTotalActivePublic() *int64 {
	return s.TotalActivePublic
}

func (s *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue) SetTotalActiveCrossAccount(v int64) *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue {
	s.TotalActiveCrossAccount = &v
	return s
}

func (s *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue) SetTotalActivePublic(v int64) *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue {
	s.TotalActivePublic = &v
	return s
}

func (s *FindingsStatisticsExternalAccessFindingsStatisticsResourceTypeStatisticsValue) Validate() error {
	return dara.Validate(s)
}
