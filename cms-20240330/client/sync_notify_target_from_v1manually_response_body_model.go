// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncNotifyTargetFromV1ManuallyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *SyncNotifyTargetFromV1ManuallyResponseBodyData) *SyncNotifyTargetFromV1ManuallyResponseBody
	GetData() *SyncNotifyTargetFromV1ManuallyResponseBodyData
	SetRequestId(v string) *SyncNotifyTargetFromV1ManuallyResponseBody
	GetRequestId() *string
}

type SyncNotifyTargetFromV1ManuallyResponseBody struct {
	// The synchronization results of notification recipients, including the merge results and conflict records for contacts, contact groups, custom webhooks, notification robots, and duty schedules.
	Data *SyncNotifyTargetFromV1ManuallyResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// A6F2C4D1-9A13-4D23-8B67-1A2B3C4D5E6F
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SyncNotifyTargetFromV1ManuallyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SyncNotifyTargetFromV1ManuallyResponseBody) GoString() string {
	return s.String()
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBody) GetData() *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	return s.Data
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBody) SetData(v *SyncNotifyTargetFromV1ManuallyResponseBodyData) *SyncNotifyTargetFromV1ManuallyResponseBody {
	s.Data = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBody) SetRequestId(v string) *SyncNotifyTargetFromV1ManuallyResponseBody {
	s.RequestId = &v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SyncNotifyTargetFromV1ManuallyResponseBodyData struct {
	// The contact group conflicts detected during this synchronization. The key is the contact group identifier `identifier`, and the value is the list of conflict records for the identifier.
	//
	// example:
	//
	// {"group1":[{"identifier":"group1","name":"O&M contact group","source":"OBS"},{"identifier":"group1","name":"group1","source":"CMS"}]}
	ConflictContactGroups map[string][]*MergeContactGroup `json:"conflictContactGroups,omitempty" xml:"conflictContactGroups,omitempty"`
	// The contact conflicts detected during this synchronization. The key is the contact identifier `identifier`, and the value is the list of conflict records for the identifier.
	//
	// example:
	//
	// {"contact1":[{"identifier":"contact1","name":"John ARMS","source":"ARMS"},{"identifier":"contact1","name":"John SLS","source":"SLS"}]}
	ConflictContacts map[string][]*MergeContact `json:"conflictContacts,omitempty" xml:"conflictContacts,omitempty"`
	// The identifier conflicts of duty schedules. The key is the duty schedule identifier `identifier`, and the value is the list of source schedules that share the same identifier with existing schedules in CloudMonitor 2.0.
	//
	// example:
	//
	// {"ops-oncall":[{"identifier":"ops-oncall","name":"ops-oncall","source":"CMS"}]}
	ConflictDuties map[string][]*MergeOncallSchedule `json:"conflictDuties,omitempty" xml:"conflictDuties,omitempty"`
	// The notification robot conflicts detected during this synchronization. The key is the configuration identifier `identifier`, and the value is the list of conflict-related records for the identifier.
	//
	// example:
	//
	// {"robot-demo-1":[{"identifier":"robot-demo-1","name":"Cloud monitoring alert robot","source":"OBS"},{"identifier":"robot-demo-1","name":"ARMS alert robot","source":"ARMS"}]}
	ConflictRobots map[string][]*MergeRobot `json:"conflictRobots,omitempty" xml:"conflictRobots,omitempty"`
	// The custom webhook conflicts detected during this synchronization. The key is the configuration identifier `identifier`, and the value is the list of conflict-related records for the identifier.
	//
	// example:
	//
	// {"webhook1":[{"identifier":"webhook1","name":"Cloud monitoring alert callback","source":"OBS"},{"identifier":"webhook1","name":"ARMS alert callback","source":"ARMS"}]}
	ConflictWebhooks map[string][]*MergeWebhook `json:"conflictWebhooks,omitempty" xml:"conflictWebhooks,omitempty"`
	// The list of contact groups merged into CloudMonitor 2.0 during this synchronization.
	MergedContactGroups []*MergeContactGroup `json:"mergedContactGroups,omitempty" xml:"mergedContactGroups,omitempty" type:"Repeated"`
	// The list of contacts merged into CloudMonitor 2.0 during this synchronization.
	MergedContacts []*MergeContact `json:"mergedContacts,omitempty" xml:"mergedContacts,omitempty" type:"Repeated"`
	// The list of duty schedules generated for CloudMonitor 2.0 during this synchronization.
	MergedDuties []*MergeOncallSchedule `json:"mergedDuties,omitempty" xml:"mergedDuties,omitempty" type:"Repeated"`
	// The list of notification robots merged into CloudMonitor 2.0 during this synchronization.
	MergedRobots []*MergeRobot `json:"mergedRobots,omitempty" xml:"mergedRobots,omitempty" type:"Repeated"`
	// The list of custom webhooks merged into CloudMonitor 2.0 during this synchronization.
	MergedWebhooks []*MergeWebhook `json:"mergedWebhooks,omitempty" xml:"mergedWebhooks,omitempty" type:"Repeated"`
}

func (s SyncNotifyTargetFromV1ManuallyResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SyncNotifyTargetFromV1ManuallyResponseBodyData) GoString() string {
	return s.String()
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetConflictContactGroups() map[string][]*MergeContactGroup {
	return s.ConflictContactGroups
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetConflictContacts() map[string][]*MergeContact {
	return s.ConflictContacts
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetConflictDuties() map[string][]*MergeOncallSchedule {
	return s.ConflictDuties
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetConflictRobots() map[string][]*MergeRobot {
	return s.ConflictRobots
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetConflictWebhooks() map[string][]*MergeWebhook {
	return s.ConflictWebhooks
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetMergedContactGroups() []*MergeContactGroup {
	return s.MergedContactGroups
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetMergedContacts() []*MergeContact {
	return s.MergedContacts
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetMergedDuties() []*MergeOncallSchedule {
	return s.MergedDuties
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetMergedRobots() []*MergeRobot {
	return s.MergedRobots
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) GetMergedWebhooks() []*MergeWebhook {
	return s.MergedWebhooks
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetConflictContactGroups(v map[string][]*MergeContactGroup) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.ConflictContactGroups = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetConflictContacts(v map[string][]*MergeContact) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.ConflictContacts = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetConflictDuties(v map[string][]*MergeOncallSchedule) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.ConflictDuties = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetConflictRobots(v map[string][]*MergeRobot) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.ConflictRobots = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetConflictWebhooks(v map[string][]*MergeWebhook) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.ConflictWebhooks = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetMergedContactGroups(v []*MergeContactGroup) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.MergedContactGroups = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetMergedContacts(v []*MergeContact) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.MergedContacts = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetMergedDuties(v []*MergeOncallSchedule) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.MergedDuties = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetMergedRobots(v []*MergeRobot) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.MergedRobots = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) SetMergedWebhooks(v []*MergeWebhook) *SyncNotifyTargetFromV1ManuallyResponseBodyData {
	s.MergedWebhooks = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponseBodyData) Validate() error {
	if s.MergedContactGroups != nil {
		for _, item := range s.MergedContactGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MergedContacts != nil {
		for _, item := range s.MergedContacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MergedDuties != nil {
		for _, item := range s.MergedDuties {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MergedRobots != nil {
		for _, item := range s.MergedRobots {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.MergedWebhooks != nil {
		for _, item := range s.MergedWebhooks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
