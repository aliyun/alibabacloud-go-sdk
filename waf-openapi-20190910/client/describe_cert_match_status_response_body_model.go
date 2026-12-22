// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertMatchStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMatchStatus(v bool) *DescribeCertMatchStatusResponseBody
	GetMatchStatus() *bool
	SetRequestId(v string) *DescribeCertMatchStatusResponseBody
	GetRequestId() *string
}

type DescribeCertMatchStatusResponseBody struct {
	// Indicates whether the certificate and private key match.
	//
	// example:
	//
	// false
	MatchStatus *bool `json:"MatchStatus,omitempty" xml:"MatchStatus,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeCertMatchStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertMatchStatusResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCertMatchStatusResponseBody) GetMatchStatus() *bool {
	return s.MatchStatus
}

func (s *DescribeCertMatchStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCertMatchStatusResponseBody) SetMatchStatus(v bool) *DescribeCertMatchStatusResponseBody {
	s.MatchStatus = &v
	return s
}

func (s *DescribeCertMatchStatusResponseBody) SetRequestId(v string) *DescribeCertMatchStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCertMatchStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
