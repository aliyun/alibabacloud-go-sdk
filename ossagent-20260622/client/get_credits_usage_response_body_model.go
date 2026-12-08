// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCreditsUsageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCredits(v float64) *GetCreditsUsageResponseBody
	GetCredits() *float64
	SetRequestId(v string) *GetCreditsUsageResponseBody
	GetRequestId() *string
}

type GetCreditsUsageResponseBody struct {
	// The monthly cumulative credits usage.
	//
	// example:
	//
	// 13721.15
	Credits *float64 `json:"credits,omitempty" xml:"credits,omitempty"`
	// Id of the request
	//
	// example:
	//
	// UUID
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetCreditsUsageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCreditsUsageResponseBody) GoString() string {
	return s.String()
}

func (s *GetCreditsUsageResponseBody) GetCredits() *float64 {
	return s.Credits
}

func (s *GetCreditsUsageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCreditsUsageResponseBody) SetCredits(v float64) *GetCreditsUsageResponseBody {
	s.Credits = &v
	return s
}

func (s *GetCreditsUsageResponseBody) SetRequestId(v string) *GetCreditsUsageResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCreditsUsageResponseBody) Validate() error {
	return dara.Validate(s)
}
