// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationsUtilityRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetMvRecommendationsUtilityRequest struct {
}

func (s GetMvRecommendationsUtilityRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationsUtilityRequest) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationsUtilityRequest) Validate() error {
	return dara.Validate(s)
}
