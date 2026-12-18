// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNodeAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIgnoreFailedNodeTasks(v bool) *UpdateNodeAttributeRequest
	GetIgnoreFailedNodeTasks() *bool
	SetKeyPairName(v string) *UpdateNodeAttributeRequest
	GetKeyPairName() *string
	SetLoginPassword(v string) *UpdateNodeAttributeRequest
	GetLoginPassword() *string
	SetNetworkOptions(v *UpdateNodeAttributeRequestNetworkOptions) *UpdateNodeAttributeRequest
	GetNetworkOptions() *UpdateNodeAttributeRequestNetworkOptions
	SetNodeIds(v []*string) *UpdateNodeAttributeRequest
	GetNodeIds() []*string
}

type UpdateNodeAttributeRequest struct {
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
	NetworkOptions *UpdateNodeAttributeRequestNetworkOptions `json:"NetworkOptions,omitempty" xml:"NetworkOptions,omitempty" type:"Struct"`
	// The list of node IDs. The nodes must be Lingjun nodes in the running state. You can call the ListClusterNodes operation to query the nodes. You can specify a maximum of 500 nodes at a time.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["e01-cn-067da4ca9c2"]
	NodeIds []*string `json:"NodeIds,omitempty" xml:"NodeIds,omitempty" type:"Repeated"`
}

func (s UpdateNodeAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNodeAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateNodeAttributeRequest) GetIgnoreFailedNodeTasks() *bool {
	return s.IgnoreFailedNodeTasks
}

func (s *UpdateNodeAttributeRequest) GetKeyPairName() *string {
	return s.KeyPairName
}

func (s *UpdateNodeAttributeRequest) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *UpdateNodeAttributeRequest) GetNetworkOptions() *UpdateNodeAttributeRequestNetworkOptions {
	return s.NetworkOptions
}

func (s *UpdateNodeAttributeRequest) GetNodeIds() []*string {
	return s.NodeIds
}

func (s *UpdateNodeAttributeRequest) SetIgnoreFailedNodeTasks(v bool) *UpdateNodeAttributeRequest {
	s.IgnoreFailedNodeTasks = &v
	return s
}

func (s *UpdateNodeAttributeRequest) SetKeyPairName(v string) *UpdateNodeAttributeRequest {
	s.KeyPairName = &v
	return s
}

func (s *UpdateNodeAttributeRequest) SetLoginPassword(v string) *UpdateNodeAttributeRequest {
	s.LoginPassword = &v
	return s
}

func (s *UpdateNodeAttributeRequest) SetNetworkOptions(v *UpdateNodeAttributeRequestNetworkOptions) *UpdateNodeAttributeRequest {
	s.NetworkOptions = v
	return s
}

func (s *UpdateNodeAttributeRequest) SetNodeIds(v []*string) *UpdateNodeAttributeRequest {
	s.NodeIds = v
	return s
}

func (s *UpdateNodeAttributeRequest) Validate() error {
	if s.NetworkOptions != nil {
		if err := s.NetworkOptions.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateNodeAttributeRequestNetworkOptions struct {
	// Specifies whether to enable jumbo frames for the nodes. Valid values:
	//
	// - false: disables jumbo frames.
	//
	// - true: enables jumbo frames.
	//
	// If the instance type supports jumbo frames, you can choose whether to enable them. If jumbo frames are enabled, the maximum transmission unit (MTU) of all elastic network interfaces (ENIs) on the node, including the primary ENI and secondary ENIs, is set to 8500. If jumbo frames are disabled, the MTU of all ENIs on the node is set to 1500.
	//
	// If the instance type does not support jumbo frames, the request is rejected and a 400 InvalidParameter error is returned regardless of whether you set this parameter to true or false.
	//
	// You can call the ListMachineNetworkInfo operation to check whether the instance type supports jumbo frames.
	//
	// Note: After you modify the jumbo frame configurations, the MTU of newly attached ENIs on the node takes effect based on the latest configurations. For nodes on which eRDMA is disabled, the modifications take effect immediately. For nodes on which eRDMA is enabled, you must run the following dhclient command to update the MTU of the primary ENI, or restart the system for the modifications to take effect:
	//
	// sudo dhclient -r eth0 && sudo dhclient eth0.
	//
	// example:
	//
	// true
	EnableJumboFrame *bool `json:"EnableJumboFrame,omitempty" xml:"EnableJumboFrame,omitempty"`
}

func (s UpdateNodeAttributeRequestNetworkOptions) String() string {
	return dara.Prettify(s)
}

func (s UpdateNodeAttributeRequestNetworkOptions) GoString() string {
	return s.String()
}

func (s *UpdateNodeAttributeRequestNetworkOptions) GetEnableJumboFrame() *bool {
	return s.EnableJumboFrame
}

func (s *UpdateNodeAttributeRequestNetworkOptions) SetEnableJumboFrame(v bool) *UpdateNodeAttributeRequestNetworkOptions {
	s.EnableJumboFrame = &v
	return s
}

func (s *UpdateNodeAttributeRequestNetworkOptions) Validate() error {
	return dara.Validate(s)
}
