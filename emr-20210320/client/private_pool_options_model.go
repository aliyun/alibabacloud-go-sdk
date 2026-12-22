// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPrivatePoolOptions interface {
	dara.Model
	String() string
	GoString() string
	SetMatchCriteria(v string) *PrivatePoolOptions
	GetMatchCriteria() *string
	SetPrivatePoolIds(v []*string) *PrivatePoolOptions
	GetPrivatePoolIds() []*string
}

type PrivatePoolOptions struct {
	// The private pool capacity options for instance startup. After an elasticity assurance or capacity reservation takes effect, private pool capacity is generated for you to select when starting instances. Valid values:
	//
	// - Open: open mode. The system automatically matches open private pool capacity. If no eligible private pool capacity is available, public pool resources are used. In this mode, you do not need to specify the PrivatePoolIds parameter.
	//
	// - Target: targeted mode. The instance is started by using the specified private pool capacity. If the specified private pool capacity is unavailable, the instance fails to start. In this mode, you must specify a private pool ID, which means the PrivatePoolIds parameter is required.
	//
	// - None: no private pool mode. The instance is started without using private pool capacity.
	//
	// Default value: None.
	//
	// example:
	//
	// Open
	MatchCriteria *string `json:"MatchCriteria,omitempty" xml:"MatchCriteria,omitempty"`
	// The list of private pool IDs.
	//
	// example:
	//
	// ["eap-bp67acfmxazb4****"]
	PrivatePoolIds []*string `json:"PrivatePoolIds,omitempty" xml:"PrivatePoolIds,omitempty" type:"Repeated"`
}

func (s PrivatePoolOptions) String() string {
	return dara.Prettify(s)
}

func (s PrivatePoolOptions) GoString() string {
	return s.String()
}

func (s *PrivatePoolOptions) GetMatchCriteria() *string {
	return s.MatchCriteria
}

func (s *PrivatePoolOptions) GetPrivatePoolIds() []*string {
	return s.PrivatePoolIds
}

func (s *PrivatePoolOptions) SetMatchCriteria(v string) *PrivatePoolOptions {
	s.MatchCriteria = &v
	return s
}

func (s *PrivatePoolOptions) SetPrivatePoolIds(v []*string) *PrivatePoolOptions {
	s.PrivatePoolIds = v
	return s
}

func (s *PrivatePoolOptions) Validate() error {
	return dara.Validate(s)
}
