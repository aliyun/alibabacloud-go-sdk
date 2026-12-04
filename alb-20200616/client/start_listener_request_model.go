// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartListenerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *StartListenerRequest
	GetClientToken() *string
	SetDryRun(v bool) *StartListenerRequest
	GetDryRun() *bool
	SetListenerId(v string) *StartListenerRequest
	GetListenerId() *string
}

type StartListenerRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate the parameter value on your client to ensure that the value is unique across different requests. The client token supports only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform only a dry run on the request. Valid values:
	//
	// - **true**: performs only a dry run and does not start the listener. The system checks whether the required parameters are specified, the request format is valid, and the service limits are met. If the request fails the dry run, the system returns an error. If the request passes the dry run, the system returns the **DryRunOperation*	- error code.
	//
	// - **false*	- (default): performs a dry run and sends the actual request. If the request passes the dry run, the system returns an `HTTP_2xx` status code and starts the listener.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the listener on the Application Load Balancing instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lsn-o4u54y73wq7b******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
}

func (s StartListenerRequest) String() string {
	return dara.Prettify(s)
}

func (s StartListenerRequest) GoString() string {
	return s.String()
}

func (s *StartListenerRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *StartListenerRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *StartListenerRequest) GetListenerId() *string {
	return s.ListenerId
}

func (s *StartListenerRequest) SetClientToken(v string) *StartListenerRequest {
	s.ClientToken = &v
	return s
}

func (s *StartListenerRequest) SetDryRun(v bool) *StartListenerRequest {
	s.DryRun = &v
	return s
}

func (s *StartListenerRequest) SetListenerId(v string) *StartListenerRequest {
	s.ListenerId = &v
	return s
}

func (s *StartListenerRequest) Validate() error {
	return dara.Validate(s)
}
