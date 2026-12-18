// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNodeAttributeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIgnoreFailedNodeTasks(v bool) *UpdateNodeAttributeShrinkRequest
	GetIgnoreFailedNodeTasks() *bool
	SetKeyPairName(v string) *UpdateNodeAttributeShrinkRequest
	GetKeyPairName() *string
	SetLoginPassword(v string) *UpdateNodeAttributeShrinkRequest
	GetLoginPassword() *string
	SetNetworkOptionsShrink(v string) *UpdateNodeAttributeShrinkRequest
	GetNetworkOptionsShrink() *string
	SetNodeIdsShrink(v string) *UpdateNodeAttributeShrinkRequest
	GetNodeIdsShrink() *string
}

type UpdateNodeAttributeShrinkRequest struct {
	// Specifies whether to ignore the nodes that fail to be modified. Valid values:
	//
	// - true: ignores the failed nodes. The task is considered successful as long as at least one node is modified.
	//
	// - false: does not ignore the failed nodes. The task fails if any node fails to be modified.
	//
	// Default value: false. Failed nodes remain in the operating state and require manual intervention.
	//
	// example:
	//
	// false
	IgnoreFailedNodeTasks *bool `json:"IgnoreFailedNodeTasks,omitempty" xml:"IgnoreFailedNodeTasks,omitempty"`
	// The name of the key pair. A non-empty string replaces the key pair bound to the nodes. An empty string ("") unbinds the key pair from the nodes. If you do not specify this parameter, the current key pair bound to the nodes is not modified.
	//
	// example:
	//
	// test-keypair
	KeyPairName *string `json:"KeyPairName,omitempty" xml:"KeyPairName,omitempty"`
	// The logon password of the nodes. A non-empty string specifies a new password for the nodes. An empty string ("") clears the password of the nodes. If you do not specify this parameter, the current password of the nodes is not modified.
	//
	// example:
	//
	// Demo****123!
	LoginPassword *string `json:"LoginPassword,omitempty" xml:"LoginPassword,omitempty"`
	// The network configurations of the nodes. If you do not specify this parameter, the current network configurations of the nodes are not modified.
	NetworkOptionsShrink *string `json:"NetworkOptions,omitempty" xml:"NetworkOptions,omitempty"`
	// The list of node IDs. The nodes must be Lingjun nodes in the running state. You can call the ListClusterNodes operation to query the nodes. You can specify a maximum of 500 nodes at a time.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["e01-cn-067da4ca9c2"]
	NodeIdsShrink *string `json:"NodeIds,omitempty" xml:"NodeIds,omitempty"`
}

func (s UpdateNodeAttributeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNodeAttributeShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateNodeAttributeShrinkRequest) GetIgnoreFailedNodeTasks() *bool {
	return s.IgnoreFailedNodeTasks
}

func (s *UpdateNodeAttributeShrinkRequest) GetKeyPairName() *string {
	return s.KeyPairName
}

func (s *UpdateNodeAttributeShrinkRequest) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *UpdateNodeAttributeShrinkRequest) GetNetworkOptionsShrink() *string {
	return s.NetworkOptionsShrink
}

func (s *UpdateNodeAttributeShrinkRequest) GetNodeIdsShrink() *string {
	return s.NodeIdsShrink
}

func (s *UpdateNodeAttributeShrinkRequest) SetIgnoreFailedNodeTasks(v bool) *UpdateNodeAttributeShrinkRequest {
	s.IgnoreFailedNodeTasks = &v
	return s
}

func (s *UpdateNodeAttributeShrinkRequest) SetKeyPairName(v string) *UpdateNodeAttributeShrinkRequest {
	s.KeyPairName = &v
	return s
}

func (s *UpdateNodeAttributeShrinkRequest) SetLoginPassword(v string) *UpdateNodeAttributeShrinkRequest {
	s.LoginPassword = &v
	return s
}

func (s *UpdateNodeAttributeShrinkRequest) SetNetworkOptionsShrink(v string) *UpdateNodeAttributeShrinkRequest {
	s.NetworkOptionsShrink = &v
	return s
}

func (s *UpdateNodeAttributeShrinkRequest) SetNodeIdsShrink(v string) *UpdateNodeAttributeShrinkRequest {
	s.NodeIdsShrink = &v
	return s
}

func (s *UpdateNodeAttributeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
