// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserCreditUsageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *QueryUserCreditUsageResponseBody
	GetRequestId() *string
	SetResult(v *QueryUserCreditUsageResponseBodyResult) *QueryUserCreditUsageResponseBody
	GetResult() *QueryUserCreditUsageResponseBodyResult
	SetSuccess(v bool) *QueryUserCreditUsageResponseBody
	GetSuccess() *bool
}

type QueryUserCreditUsageResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// DC4E1E63-B337-44F8-8C22-6F00DF67E2C3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The actual result returned by the service.
	//
	// example:
	//
	// {}
	Result *QueryUserCreditUsageResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryUserCreditUsageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryUserCreditUsageResponseBody) GoString() string {
	return s.String()
}

func (s *QueryUserCreditUsageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryUserCreditUsageResponseBody) GetResult() *QueryUserCreditUsageResponseBodyResult {
	return s.Result
}

func (s *QueryUserCreditUsageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryUserCreditUsageResponseBody) SetRequestId(v string) *QueryUserCreditUsageResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryUserCreditUsageResponseBody) SetResult(v *QueryUserCreditUsageResponseBodyResult) *QueryUserCreditUsageResponseBody {
	s.Result = v
	return s
}

func (s *QueryUserCreditUsageResponseBody) SetSuccess(v bool) *QueryUserCreditUsageResponseBody {
	s.Success = &v
	return s
}

func (s *QueryUserCreditUsageResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryUserCreditUsageResponseBodyResult struct {
	// Indicates whether more pages exist.
	//
	// example:
	//
	// true
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"PageNum,omitempty" xml:"PageNum,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of credit usage details for members on the current page.
	//
	// example:
	//
	// []
	Records []*QueryUserCreditUsageResponseBodyResultRecords `json:"Records,omitempty" xml:"Records,omitempty" type:"Repeated"`
	// The total number of members that meet the filter conditions. If no valid credit cycle pool exists, 0 is returned.
	//
	// example:
	//
	// 492
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s QueryUserCreditUsageResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s QueryUserCreditUsageResponseBodyResult) GoString() string {
	return s.String()
}

func (s *QueryUserCreditUsageResponseBodyResult) GetHasMore() *bool {
	return s.HasMore
}

func (s *QueryUserCreditUsageResponseBodyResult) GetPageNum() *int32 {
	return s.PageNum
}

func (s *QueryUserCreditUsageResponseBodyResult) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryUserCreditUsageResponseBodyResult) GetRecords() []*QueryUserCreditUsageResponseBodyResultRecords {
	return s.Records
}

func (s *QueryUserCreditUsageResponseBodyResult) GetTotal() *int64 {
	return s.Total
}

func (s *QueryUserCreditUsageResponseBodyResult) SetHasMore(v bool) *QueryUserCreditUsageResponseBodyResult {
	s.HasMore = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResult) SetPageNum(v int32) *QueryUserCreditUsageResponseBodyResult {
	s.PageNum = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResult) SetPageSize(v int32) *QueryUserCreditUsageResponseBodyResult {
	s.PageSize = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResult) SetRecords(v []*QueryUserCreditUsageResponseBodyResultRecords) *QueryUserCreditUsageResponseBodyResult {
	s.Records = v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResult) SetTotal(v int64) *QueryUserCreditUsageResponseBodyResult {
	s.Total = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResult) Validate() error {
	if s.Records != nil {
		for _, item := range s.Records {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type QueryUserCreditUsageResponseBodyResultRecords struct {
	// The current consumption progress, represented as a decimal ratio without a cap. If a limit exists, the value is the used credit divided by the limit, rounded to four decimal places. If there is no limit, the value is null. If the account is locked, the value is 0.
	//
	// example:
	//
	// 11
	ConsumeProgress *float64 `json:"ConsumeProgress,omitempty" xml:"ConsumeProgress,omitempty"`
	// The current effective credit consumption limit for the user. Valid values:
	//
	// - null: No limit.
	//
	// - 0: Locked (consumption is prohibited).
	//
	// - Greater than 0: The specific limit value.
	//
	// example:
	//
	// 100
	CreditLimit *float64 `json:"CreditLimit,omitempty" xml:"CreditLimit,omitempty"`
	// The username, which is the nickname of the organization member.
	//
	// example:
	//
	// test
	Nick *string `json:"Nick,omitempty" xml:"Nick,omitempty"`
	// The remaining available credit within the current usage cycle. If there is no limit, the value is null.
	//
	// example:
	//
	// 11
	RemainingCredit *float64 `json:"RemainingCredit,omitempty" xml:"RemainingCredit,omitempty"`
	// The credit actually consumed within the current usage cycle.
	//
	// example:
	//
	// 11
	UsedCredit *float64 `json:"UsedCredit,omitempty" xml:"UsedCredit,omitempty"`
	// The Quick BI user ID.
	//
	// example:
	//
	// asdasf
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The user account name.
	//
	// example:
	//
	// test
	YunAccount *string `json:"YunAccount,omitempty" xml:"YunAccount,omitempty"`
}

func (s QueryUserCreditUsageResponseBodyResultRecords) String() string {
	return dara.Prettify(s)
}

func (s QueryUserCreditUsageResponseBodyResultRecords) GoString() string {
	return s.String()
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) GetConsumeProgress() *float64 {
	return s.ConsumeProgress
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) GetCreditLimit() *float64 {
	return s.CreditLimit
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) GetNick() *string {
	return s.Nick
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) GetRemainingCredit() *float64 {
	return s.RemainingCredit
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) GetUsedCredit() *float64 {
	return s.UsedCredit
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) GetUserId() *string {
	return s.UserId
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) GetYunAccount() *string {
	return s.YunAccount
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) SetConsumeProgress(v float64) *QueryUserCreditUsageResponseBodyResultRecords {
	s.ConsumeProgress = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) SetCreditLimit(v float64) *QueryUserCreditUsageResponseBodyResultRecords {
	s.CreditLimit = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) SetNick(v string) *QueryUserCreditUsageResponseBodyResultRecords {
	s.Nick = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) SetRemainingCredit(v float64) *QueryUserCreditUsageResponseBodyResultRecords {
	s.RemainingCredit = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) SetUsedCredit(v float64) *QueryUserCreditUsageResponseBodyResultRecords {
	s.UsedCredit = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) SetUserId(v string) *QueryUserCreditUsageResponseBodyResultRecords {
	s.UserId = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) SetYunAccount(v string) *QueryUserCreditUsageResponseBodyResultRecords {
	s.YunAccount = &v
	return s
}

func (s *QueryUserCreditUsageResponseBodyResultRecords) Validate() error {
	return dara.Validate(s)
}
