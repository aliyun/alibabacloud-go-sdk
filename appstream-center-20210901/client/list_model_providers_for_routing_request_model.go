// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelProvidersForRoutingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRoutingScene(v string) *ListModelProvidersForRoutingRequest
	GetRoutingScene() *string
}

type ListModelProvidersForRoutingRequest struct {
	// The routing scenario. This parameter is case-sensitive. Valid values: Chat and VideoGeneration.
	//
	// This parameter is required.
	//
	// example:
	//
	// VideoGeneration
	RoutingScene *string `json:"RoutingScene,omitempty" xml:"RoutingScene,omitempty"`
}

func (s ListModelProvidersForRoutingRequest) String() string {
	return dara.Prettify(s)
}

func (s ListModelProvidersForRoutingRequest) GoString() string {
	return s.String()
}

func (s *ListModelProvidersForRoutingRequest) GetRoutingScene() *string {
	return s.RoutingScene
}

func (s *ListModelProvidersForRoutingRequest) SetRoutingScene(v string) *ListModelProvidersForRoutingRequest {
	s.RoutingScene = &v
	return s
}

func (s *ListModelProvidersForRoutingRequest) Validate() error {
	return dara.Validate(s)
}
