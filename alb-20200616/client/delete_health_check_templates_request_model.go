// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteHealthCheckTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DeleteHealthCheckTemplatesRequest
	GetClientToken() *string
	SetDryRun(v bool) *DeleteHealthCheckTemplatesRequest
	GetDryRun() *bool
	SetHealthCheckTemplateIds(v []*string) *DeleteHealthCheckTemplatesRequest
	GetHealthCheckTemplateIds() []*string
}

type DeleteHealthCheckTemplatesRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate the token value from your client and ensure that it is unique across different requests. The client token can only contain ASCII characters.
	//
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request is different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run without creating resources. The system checks whether required parameters are specified, the request format, and service limits. If the request fails the check, the corresponding error is returned. If the request passes the check, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the check, the **http_2xx*	- status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The IDs of the health check templates. You can specify up to 10 IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// acl-123
	HealthCheckTemplateIds []*string `json:"HealthCheckTemplateIds,omitempty" xml:"HealthCheckTemplateIds,omitempty" type:"Repeated"`
}

func (s DeleteHealthCheckTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteHealthCheckTemplatesRequest) GoString() string {
	return s.String()
}

func (s *DeleteHealthCheckTemplatesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteHealthCheckTemplatesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteHealthCheckTemplatesRequest) GetHealthCheckTemplateIds() []*string {
	return s.HealthCheckTemplateIds
}

func (s *DeleteHealthCheckTemplatesRequest) SetClientToken(v string) *DeleteHealthCheckTemplatesRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteHealthCheckTemplatesRequest) SetDryRun(v bool) *DeleteHealthCheckTemplatesRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteHealthCheckTemplatesRequest) SetHealthCheckTemplateIds(v []*string) *DeleteHealthCheckTemplatesRequest {
	s.HealthCheckTemplateIds = v
	return s
}

func (s *DeleteHealthCheckTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
