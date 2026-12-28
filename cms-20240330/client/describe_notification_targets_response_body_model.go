// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNotificationTargetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeNotificationTargetsResponseBody
	GetRequestId() *string
	SetTargets(v []*DescribeNotificationTargetsResponseBodyTargets) *DescribeNotificationTargetsResponseBody
	GetTargets() []*DescribeNotificationTargetsResponseBodyTargets
	SetTotalCount(v int32) *DescribeNotificationTargetsResponseBody
	GetTotalCount() *int32
}

type DescribeNotificationTargetsResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 81A7C20D-CED4-2B35-A518-6D7E92407483
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of notification targets returned in this query. Each target includes an identifier, a display name, and a list of channels.
	Targets []*DescribeNotificationTargetsResponseBodyTargets `json:"targets,omitempty" xml:"targets,omitempty" type:"Repeated"`
	// The number of notification targets returned in this request, which is equal to the number of elements in `targets`.
	//
	// example:
	//
	// 2
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s DescribeNotificationTargetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeNotificationTargetsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeNotificationTargetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeNotificationTargetsResponseBody) GetTargets() []*DescribeNotificationTargetsResponseBodyTargets {
	return s.Targets
}

func (s *DescribeNotificationTargetsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeNotificationTargetsResponseBody) SetRequestId(v string) *DescribeNotificationTargetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeNotificationTargetsResponseBody) SetTargets(v []*DescribeNotificationTargetsResponseBodyTargets) *DescribeNotificationTargetsResponseBody {
	s.Targets = v
	return s
}

func (s *DescribeNotificationTargetsResponseBody) SetTotalCount(v int32) *DescribeNotificationTargetsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeNotificationTargetsResponseBody) Validate() error {
	if s.Targets != nil {
		for _, item := range s.Targets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeNotificationTargetsResponseBodyTargets struct {
	// The list of notification channels returned in this query. If `channelType` is specified, only channels of that type are returned for each target.
	Channels []*DescribeNotificationTargetsResponseBodyTargetsChannels `json:"channels,omitempty" xml:"channels,omitempty" type:"Repeated"`
	// The identifier of the notification target. You can use this value to specify the receiving target when sending notifications.
	//
	// example:
	//
	// opscontact
	Identifier *string `json:"identifier,omitempty" xml:"identifier,omitempty"`
	// The display name of the notification target.
	//
	// example:
	//
	// Operations Duty
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s DescribeNotificationTargetsResponseBodyTargets) String() string {
	return dara.Prettify(s)
}

func (s DescribeNotificationTargetsResponseBodyTargets) GoString() string {
	return s.String()
}

func (s *DescribeNotificationTargetsResponseBodyTargets) GetChannels() []*DescribeNotificationTargetsResponseBodyTargetsChannels {
	return s.Channels
}

func (s *DescribeNotificationTargetsResponseBodyTargets) GetIdentifier() *string {
	return s.Identifier
}

func (s *DescribeNotificationTargetsResponseBodyTargets) GetName() *string {
	return s.Name
}

func (s *DescribeNotificationTargetsResponseBodyTargets) SetChannels(v []*DescribeNotificationTargetsResponseBodyTargetsChannels) *DescribeNotificationTargetsResponseBodyTargets {
	s.Channels = v
	return s
}

func (s *DescribeNotificationTargetsResponseBodyTargets) SetIdentifier(v string) *DescribeNotificationTargetsResponseBodyTargets {
	s.Identifier = &v
	return s
}

func (s *DescribeNotificationTargetsResponseBodyTargets) SetName(v string) *DescribeNotificationTargetsResponseBodyTargets {
	s.Name = &v
	return s
}

func (s *DescribeNotificationTargetsResponseBodyTargets) Validate() error {
	if s.Channels != nil {
		for _, item := range s.Channels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeNotificationTargetsResponseBodyTargetsChannels struct {
	// The notification address of the channel. Email channels return email addresses, SMS and call channels return phone numbers, and webhook channels return webhook URLs.
	//
	// example:
	//
	// ops@example.com
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// The type of the channel. The valid values are the same as the enum values of the `channelType` request parameter.
	//
	// example:
	//
	// EMAIL
	ChannelType *string `json:"channelType,omitempty" xml:"channelType,omitempty"`
	// Indicates whether the channel address is verified. This field is returned only for email, SMS, and call channels. A value of `true` indicates that the address is verified. A value of `false` indicates that the address is not verified.
	Verified *bool `json:"verified,omitempty" xml:"verified,omitempty"`
}

func (s DescribeNotificationTargetsResponseBodyTargetsChannels) String() string {
	return dara.Prettify(s)
}

func (s DescribeNotificationTargetsResponseBodyTargetsChannels) GoString() string {
	return s.String()
}

func (s *DescribeNotificationTargetsResponseBodyTargetsChannels) GetAddress() *string {
	return s.Address
}

func (s *DescribeNotificationTargetsResponseBodyTargetsChannels) GetChannelType() *string {
	return s.ChannelType
}

func (s *DescribeNotificationTargetsResponseBodyTargetsChannels) GetVerified() *bool {
	return s.Verified
}

func (s *DescribeNotificationTargetsResponseBodyTargetsChannels) SetAddress(v string) *DescribeNotificationTargetsResponseBodyTargetsChannels {
	s.Address = &v
	return s
}

func (s *DescribeNotificationTargetsResponseBodyTargetsChannels) SetChannelType(v string) *DescribeNotificationTargetsResponseBodyTargetsChannels {
	s.ChannelType = &v
	return s
}

func (s *DescribeNotificationTargetsResponseBodyTargetsChannels) SetVerified(v bool) *DescribeNotificationTargetsResponseBodyTargetsChannels {
	s.Verified = &v
	return s
}

func (s *DescribeNotificationTargetsResponseBodyTargetsChannels) Validate() error {
	return dara.Validate(s)
}
