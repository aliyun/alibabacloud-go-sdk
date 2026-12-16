// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModelSelectionDelta interface {
	dara.Model
	String() string
	GoString() string
	SetAddModelCardIds(v []*string) *ModelSelectionDelta
	GetAddModelCardIds() []*string
	SetAddModelGroupIds(v []*string) *ModelSelectionDelta
	GetAddModelGroupIds() []*string
	SetCloseModelCardIds(v []*string) *ModelSelectionDelta
	GetCloseModelCardIds() []*string
	SetRemoveModelCardIds(v []*string) *ModelSelectionDelta
	GetRemoveModelCardIds() []*string
	SetRemoveModelGroupIds(v []*string) *ModelSelectionDelta
	GetRemoveModelGroupIds() []*string
}

type ModelSelectionDelta struct {
	// The actual source model IDs to add to the unique ModelAPI. Already selected IDs are not added again.
	AddModelCardIds []*string `json:"addModelCardIds,omitempty" xml:"addModelCardIds,omitempty" type:"Repeated"`
	// The model group IDs to add to the enabled scope. The models are enabled based on the current members of the group.
	AddModelGroupIds []*string `json:"addModelGroupIds,omitempty" xml:"addModelGroupIds,omitempty" type:"Repeated"`
	// The model IDs for which to disable direct invocation entry points. Other models can still use them as fallbacks or logical model targets.
	CloseModelCardIds []*string `json:"closeModelCardIds,omitempty" xml:"closeModelCardIds,omitempty" type:"Repeated"`
	// The actual source model IDs to remove from the unique ModelAPI. This does not delete the models from the source, and you cannot clear the API or remove fallback models that are still referenced by other entry points.
	RemoveModelCardIds []*string `json:"removeModelCardIds,omitempty" xml:"removeModelCardIds,omitempty" type:"Repeated"`
	// The model group IDs to remove from the enabled scope. Models that are still included in other selections remain enabled.
	RemoveModelGroupIds []*string `json:"removeModelGroupIds,omitempty" xml:"removeModelGroupIds,omitempty" type:"Repeated"`
}

func (s ModelSelectionDelta) String() string {
	return dara.Prettify(s)
}

func (s ModelSelectionDelta) GoString() string {
	return s.String()
}

func (s *ModelSelectionDelta) GetAddModelCardIds() []*string {
	return s.AddModelCardIds
}

func (s *ModelSelectionDelta) GetAddModelGroupIds() []*string {
	return s.AddModelGroupIds
}

func (s *ModelSelectionDelta) GetCloseModelCardIds() []*string {
	return s.CloseModelCardIds
}

func (s *ModelSelectionDelta) GetRemoveModelCardIds() []*string {
	return s.RemoveModelCardIds
}

func (s *ModelSelectionDelta) GetRemoveModelGroupIds() []*string {
	return s.RemoveModelGroupIds
}

func (s *ModelSelectionDelta) SetAddModelCardIds(v []*string) *ModelSelectionDelta {
	s.AddModelCardIds = v
	return s
}

func (s *ModelSelectionDelta) SetAddModelGroupIds(v []*string) *ModelSelectionDelta {
	s.AddModelGroupIds = v
	return s
}

func (s *ModelSelectionDelta) SetCloseModelCardIds(v []*string) *ModelSelectionDelta {
	s.CloseModelCardIds = v
	return s
}

func (s *ModelSelectionDelta) SetRemoveModelCardIds(v []*string) *ModelSelectionDelta {
	s.RemoveModelCardIds = v
	return s
}

func (s *ModelSelectionDelta) SetRemoveModelGroupIds(v []*string) *ModelSelectionDelta {
	s.RemoveModelGroupIds = v
	return s
}

func (s *ModelSelectionDelta) Validate() error {
	return dara.Validate(s)
}
