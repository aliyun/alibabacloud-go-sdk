// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeReportRecipientStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetReportRecipientList(v []*DescribeReportRecipientStatusResponseBodyReportRecipientList) *DescribeReportRecipientStatusResponseBody
	GetReportRecipientList() []*DescribeReportRecipientStatusResponseBodyReportRecipientList
	SetRequestId(v string) *DescribeReportRecipientStatusResponseBody
	GetRequestId() *string
}

type DescribeReportRecipientStatusResponseBody struct {
	// The list of report contacts.
	ReportRecipientList []*DescribeReportRecipientStatusResponseBodyReportRecipientList `json:"ReportRecipientList,omitempty" xml:"ReportRecipientList,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// D65AADFC-1D20-5A6A-8F6A-9FA53C0DC1F8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeReportRecipientStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeReportRecipientStatusResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeReportRecipientStatusResponseBody) GetReportRecipientList() []*DescribeReportRecipientStatusResponseBodyReportRecipientList {
	return s.ReportRecipientList
}

func (s *DescribeReportRecipientStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeReportRecipientStatusResponseBody) SetReportRecipientList(v []*DescribeReportRecipientStatusResponseBodyReportRecipientList) *DescribeReportRecipientStatusResponseBody {
	s.ReportRecipientList = v
	return s
}

func (s *DescribeReportRecipientStatusResponseBody) SetRequestId(v string) *DescribeReportRecipientStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeReportRecipientStatusResponseBody) Validate() error {
	if s.ReportRecipientList != nil {
		for _, item := range s.ReportRecipientList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeReportRecipientStatusResponseBodyReportRecipientList struct {
	// Indicates whether the email address is verified. Valid values:
	//
	// - 0: Not verified.
	//
	// - 1: Verified.
	//
	// > If the email address is not added to the security report, an empty value is returned.
	//
	// example:
	//
	// 1
	IsVerify *int32 `json:"IsVerify,omitempty" xml:"IsVerify,omitempty"`
	// The email address of the contact.
	//
	// > If the email address is not added to the security report, an empty value is returned.
	//
	// example:
	//
	// username@example.com
	Recipient *string `json:"Recipient,omitempty" xml:"Recipient,omitempty"`
}

func (s DescribeReportRecipientStatusResponseBodyReportRecipientList) String() string {
	return dara.Prettify(s)
}

func (s DescribeReportRecipientStatusResponseBodyReportRecipientList) GoString() string {
	return s.String()
}

func (s *DescribeReportRecipientStatusResponseBodyReportRecipientList) GetIsVerify() *int32 {
	return s.IsVerify
}

func (s *DescribeReportRecipientStatusResponseBodyReportRecipientList) GetRecipient() *string {
	return s.Recipient
}

func (s *DescribeReportRecipientStatusResponseBodyReportRecipientList) SetIsVerify(v int32) *DescribeReportRecipientStatusResponseBodyReportRecipientList {
	s.IsVerify = &v
	return s
}

func (s *DescribeReportRecipientStatusResponseBodyReportRecipientList) SetRecipient(v string) *DescribeReportRecipientStatusResponseBodyReportRecipientList {
	s.Recipient = &v
	return s
}

func (s *DescribeReportRecipientStatusResponseBodyReportRecipientList) Validate() error {
	return dara.Validate(s)
}
