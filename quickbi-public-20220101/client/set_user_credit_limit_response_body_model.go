// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetUserCreditLimitResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SetUserCreditLimitResponseBody
	GetRequestId() *string
	SetResult(v *SetUserCreditLimitResponseBodyResult) *SetUserCreditLimitResponseBody
	GetResult() *SetUserCreditLimitResponseBodyResult
	SetSuccess(v bool) *SetUserCreditLimitResponseBody
	GetSuccess() *bool
}

type SetUserCreditLimitResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// D787E*****05DF8D885
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The response result.
	//
	// example:
	//
	// {}
	Result *SetUserCreditLimitResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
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

func (s SetUserCreditLimitResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetUserCreditLimitResponseBody) GoString() string {
	return s.String()
}

func (s *SetUserCreditLimitResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetUserCreditLimitResponseBody) GetResult() *SetUserCreditLimitResponseBodyResult {
	return s.Result
}

func (s *SetUserCreditLimitResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SetUserCreditLimitResponseBody) SetRequestId(v string) *SetUserCreditLimitResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetUserCreditLimitResponseBody) SetResult(v *SetUserCreditLimitResponseBodyResult) *SetUserCreditLimitResponseBody {
	s.Result = v
	return s
}

func (s *SetUserCreditLimitResponseBody) SetSuccess(v bool) *SetUserCreditLimitResponseBody {
	s.Success = &v
	return s
}

func (s *SetUserCreditLimitResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SetUserCreditLimitResponseBodyResult struct {
	// The list of details for members whose settings failed. An empty array is returned if all settings succeed or the group is empty.
	//
	// example:
	//
	// []
	FailedList []*SetUserCreditLimitResponseBodyResultFailedList `json:"FailedList,omitempty" xml:"FailedList,omitempty" type:"Repeated"`
	// The number of members for whom the individual limit was successfully set. Returns 0 for a valid empty user group.
	//
	// example:
	//
	// 1
	SuccessCount *int32 `json:"SuccessCount,omitempty" xml:"SuccessCount,omitempty"`
}

func (s SetUserCreditLimitResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s SetUserCreditLimitResponseBodyResult) GoString() string {
	return s.String()
}

func (s *SetUserCreditLimitResponseBodyResult) GetFailedList() []*SetUserCreditLimitResponseBodyResultFailedList {
	return s.FailedList
}

func (s *SetUserCreditLimitResponseBodyResult) GetSuccessCount() *int32 {
	return s.SuccessCount
}

func (s *SetUserCreditLimitResponseBodyResult) SetFailedList(v []*SetUserCreditLimitResponseBodyResultFailedList) *SetUserCreditLimitResponseBodyResult {
	s.FailedList = v
	return s
}

func (s *SetUserCreditLimitResponseBodyResult) SetSuccessCount(v int32) *SetUserCreditLimitResponseBodyResult {
	s.SuccessCount = &v
	return s
}

func (s *SetUserCreditLimitResponseBodyResult) Validate() error {
	if s.FailedList != nil {
		for _, item := range s.FailedList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SetUserCreditLimitResponseBodyResultFailedList struct {
	// The reason for the failure. Examples: the user is not in the organization or has expired, or a system exception occurred. Retry the operation.
	//
	// example:
	//
	// some ip in cidr has been allocated
	FailReason *string `json:"FailReason,omitempty" xml:"FailReason,omitempty"`
	// The nickname of the failed user. This value is null if the user record is not found.
	//
	// example:
	//
	// test
	Nick *string `json:"Nick,omitempty" xml:"Nick,omitempty"`
	// The Quick BI user ID of the failed user.
	//
	// example:
	//
	// asdasfa
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s SetUserCreditLimitResponseBodyResultFailedList) String() string {
	return dara.Prettify(s)
}

func (s SetUserCreditLimitResponseBodyResultFailedList) GoString() string {
	return s.String()
}

func (s *SetUserCreditLimitResponseBodyResultFailedList) GetFailReason() *string {
	return s.FailReason
}

func (s *SetUserCreditLimitResponseBodyResultFailedList) GetNick() *string {
	return s.Nick
}

func (s *SetUserCreditLimitResponseBodyResultFailedList) GetUserId() *string {
	return s.UserId
}

func (s *SetUserCreditLimitResponseBodyResultFailedList) SetFailReason(v string) *SetUserCreditLimitResponseBodyResultFailedList {
	s.FailReason = &v
	return s
}

func (s *SetUserCreditLimitResponseBodyResultFailedList) SetNick(v string) *SetUserCreditLimitResponseBodyResultFailedList {
	s.Nick = &v
	return s
}

func (s *SetUserCreditLimitResponseBodyResultFailedList) SetUserId(v string) *SetUserCreditLimitResponseBodyResultFailedList {
	s.UserId = &v
	return s
}

func (s *SetUserCreditLimitResponseBodyResultFailedList) Validate() error {
	return dara.Validate(s)
}
