// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFeedbackSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetFeedbackSummaryRequest struct {
}

func (s GetFeedbackSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFeedbackSummaryRequest) GoString() string {
	return s.String()
}

func (s *GetFeedbackSummaryRequest) Validate() error {
	return dara.Validate(s)
}
