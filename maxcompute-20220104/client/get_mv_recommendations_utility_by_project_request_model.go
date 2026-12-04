// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationsUtilityByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetMvRecommendationsUtilityByProjectRequest struct {
}

func (s GetMvRecommendationsUtilityByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationsUtilityByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationsUtilityByProjectRequest) Validate() error {
	return dara.Validate(s)
}
