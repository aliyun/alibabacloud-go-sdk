// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteHttpApiRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DeleteHttpApiRequest
	GetClientToken() *string
	SetDryRun(v bool) *DeleteHttpApiRequest
	GetDryRun() *bool
}

type DeleteHttpApiRequest struct {
	// The client token that is used to ensure idempotence. If you use the same client token and request parameters to repeatedly call this operation on the same HTTP API, the system returns the result of the first successful call.
	//
	// example:
	//
	// delete-http-api-client-token-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// Specifies whether to perform only a dry run. If you set this parameter to true, the system performs all synchronous checks that are identical to those in an actual deletion, including deletion admission checks such as preventing the deletion of published APIs. However, the system does not delete the API, clean up any associated configurations, or produce side effects. If this parameter is left empty or set to false, the behavior is the same as that of the existing version.
	DryRun *bool `json:"dryRun,omitempty" xml:"dryRun,omitempty"`
}

func (s DeleteHttpApiRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteHttpApiRequest) GoString() string {
	return s.String()
}

func (s *DeleteHttpApiRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteHttpApiRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteHttpApiRequest) SetClientToken(v string) *DeleteHttpApiRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteHttpApiRequest) SetDryRun(v bool) *DeleteHttpApiRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteHttpApiRequest) Validate() error {
	return dara.Validate(s)
}
