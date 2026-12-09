// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHotReplaceSpec interface {
	dara.Model
	String() string
	GoString() string
	SetPodNames(v []*string) *HotReplaceSpec
	GetPodNames() []*string
	SetPreparationTimeoutSeconds(v int32) *HotReplaceSpec
	GetPreparationTimeoutSeconds() *int32
}

type HotReplaceSpec struct {
	// The list of pods to be replaced, such as dlcxxx-master-0 and dlcxxx-worker-1.
	//
	// example:
	//
	// [
	//
	//   "dlcxxx-master-0",
	//
	//   "dlcxxx-worker-0"
	//
	// ]
	PodNames []*string `json:"PodNames,omitempty" xml:"PodNames,omitempty" type:"Repeated"`
	// The timeout period for preparing standby resources. Default value: 600 seconds.
	//
	// example:
	//
	// 300
	PreparationTimeoutSeconds *int32 `json:"PreparationTimeoutSeconds,omitempty" xml:"PreparationTimeoutSeconds,omitempty"`
}

func (s HotReplaceSpec) String() string {
	return dara.Prettify(s)
}

func (s HotReplaceSpec) GoString() string {
	return s.String()
}

func (s *HotReplaceSpec) GetPodNames() []*string {
	return s.PodNames
}

func (s *HotReplaceSpec) GetPreparationTimeoutSeconds() *int32 {
	return s.PreparationTimeoutSeconds
}

func (s *HotReplaceSpec) SetPodNames(v []*string) *HotReplaceSpec {
	s.PodNames = v
	return s
}

func (s *HotReplaceSpec) SetPreparationTimeoutSeconds(v int32) *HotReplaceSpec {
	s.PreparationTimeoutSeconds = &v
	return s
}

func (s *HotReplaceSpec) Validate() error {
	return dara.Validate(s)
}
