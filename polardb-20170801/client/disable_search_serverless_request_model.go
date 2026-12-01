// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSearchServerlessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DisableSearchServerlessRequest
	GetDBClusterId() *string
}

type DisableSearchServerlessRequest struct {
	// The ID of the parent PolarDB primary cluster, which is used to locate the associated Search cluster. This is not the Search cluster ID. This operation affects only Search and does not affect DB Serverless.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-bp10gr51qasnl****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
}

func (s DisableSearchServerlessRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableSearchServerlessRequest) GoString() string {
	return s.String()
}

func (s *DisableSearchServerlessRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DisableSearchServerlessRequest) SetDBClusterId(v string) *DisableSearchServerlessRequest {
	s.DBClusterId = &v
	return s
}

func (s *DisableSearchServerlessRequest) Validate() error {
	return dara.Validate(s)
}
