// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAScriptsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAScriptIds(v []*string) *DeleteAScriptsRequest
	GetAScriptIds() []*string
	SetClientToken(v string) *DeleteAScriptsRequest
	GetClientToken() *string
	SetDryRun(v bool) *DeleteAScriptsRequest
	GetDryRun() *bool
}

type DeleteAScriptsRequest struct {
	// The IDs of the programmable scripts.
	//
	// This parameter is required.
	AScriptIds []*string `json:"AScriptIds,omitempty" xml:"AScriptIds,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request. You can generate the value from your client and ensure that the value is unique among different requests. The client token can contain only ASCII characters. If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// f516e84e-fc0c-4c2d-a461-6cd77******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - **true**: performs a dry run and does not delete the programmable scripts. The system checks whether required parameters are specified, the request format, and service limits. If the check fails, the system returns an error. If the check succeeds, the system returns the `DryRunOperation` error code.
	//
	// - **false*	- (default): performs a regular request. If the check succeeds, the system returns an HTTP 2xx status code and performs the operation.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
}

func (s DeleteAScriptsRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAScriptsRequest) GoString() string {
	return s.String()
}

func (s *DeleteAScriptsRequest) GetAScriptIds() []*string {
	return s.AScriptIds
}

func (s *DeleteAScriptsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteAScriptsRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteAScriptsRequest) SetAScriptIds(v []*string) *DeleteAScriptsRequest {
	s.AScriptIds = v
	return s
}

func (s *DeleteAScriptsRequest) SetClientToken(v string) *DeleteAScriptsRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteAScriptsRequest) SetDryRun(v bool) *DeleteAScriptsRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteAScriptsRequest) Validate() error {
	return dara.Validate(s)
}
