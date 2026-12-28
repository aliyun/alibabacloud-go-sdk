// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLFlowAnalysisResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEvalOnly(v bool) *GetRLFlowAnalysisResponseBody
	GetEvalOnly() *bool
	SetFound(v bool) *GetRLFlowAnalysisResponseBody
	GetFound() *bool
	SetFunnel(v []*RLFlowFunnelStage) *GetRLFlowAnalysisResponseBody
	GetFunnel() []*RLFlowFunnelStage
	SetInflightByMilestone(v []*RLFlowMilestoneCount) *GetRLFlowAnalysisResponseBody
	GetInflightByMilestone() []*RLFlowMilestoneCount
	SetJobId(v string) *GetRLFlowAnalysisResponseBody
	GetJobId() *string
	SetMegaStepOffset(v int64) *GetRLFlowAnalysisResponseBody
	GetMegaStepOffset() *int64
	SetNowMs(v int64) *GetRLFlowAnalysisResponseBody
	GetNowMs() *int64
	SetRequestId(v string) *GetRLFlowAnalysisResponseBody
	GetRequestId() *string
	SetSankey(v *RLFlowSankey) *GetRLFlowAnalysisResponseBody
	GetSankey() *RLFlowSankey
	SetStepSource(v string) *GetRLFlowAnalysisResponseBody
	GetStepSource() *string
	SetSteps(v []*RLFlowStep) *GetRLFlowAnalysisResponseBody
	GetSteps() []*RLFlowStep
	SetStuck(v []*RLFlowStuckItem) *GetRLFlowAnalysisResponseBody
	GetStuck() []*RLFlowStuckItem
	SetTotals(v *RLFlowTotals) *GetRLFlowAnalysisResponseBody
	GetTotals() *RLFlowTotals
	SetTransitions(v []*RLFlowTransition) *GetRLFlowAnalysisResponseBody
	GetTransitions() []*RLFlowTransition
	SetTurns(v *RLFlowTurns) *GetRLFlowAnalysisResponseBody
	GetTurns() *RLFlowTurns
	SetWaste(v *RLFlowWaste) *GetRLFlowAnalysisResponseBody
	GetWaste() *RLFlowWaste
}

type GetRLFlowAnalysisResponseBody struct {
	// Indicates whether the result uses the evaluation process. If TrajectoryKind is set to eval, this parameter is true even if no matching trajectories are found. If TrajectoryKind is omitted or left empty, this parameter is true only when the query window contains only evaluation trajectories.
	//
	// example:
	//
	// true
	EvalOnly *bool `json:"EvalOnly,omitempty" xml:"EvalOnly,omitempty"`
	// Indicates whether trajectory data exists within the window.
	//
	// example:
	//
	// true
	Found *bool `json:"Found,omitempty" xml:"Found,omitempty"`
	// The trajectory flow funnel with six levels: traj, dispatch, run, push, selected, and trained.
	Funnel []*RLFlowFunnelStage `json:"Funnel,omitempty" xml:"Funnel,omitempty" type:"Repeated"`
	// The count of in-flight trajectories by milestone, sorted by Count in descending order.
	InflightByMilestone []*RLFlowMilestoneCount `json:"InflightByMilestone,omitempty" xml:"InflightByMilestone,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// dlc-20210126170216-xxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The offset of the Megatron global_step relative to the FORM_BATCH batch_id. Valid values: 0 and 1.
	//
	// example:
	//
	// 0
	MegaStepOffset *int64 `json:"MegaStepOffset,omitempty" xml:"MegaStepOffset,omitempty"`
	// The server observation time in milliseconds, calculated as min(EndTime, now). This is the baseline for calculating in-flight idle time.
	//
	// example:
	//
	// 1787475397000
	NowMs *int64 `json:"NowMs,omitempty" xml:"NowMs,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The Sankey diagram.
	//
	// if can be null:
	// true
	Sankey *RLFlowSankey `json:"Sankey,omitempty" xml:"Sankey,omitempty"`
	// The time source for steps. A value of progress indicates that the time is obtained from the step markers in the node logs. A value of trace indicates that the time is aligned with the global_step in the trace. An empty value indicates that no step data is available.
	//
	// example:
	//
	// progress
	StepSource *string `json:"StepSource,omitempty" xml:"StepSource,omitempty"`
	// The step production-consumption view.
	Steps []*RLFlowStep `json:"Steps,omitempty" xml:"Steps,omitempty" type:"Repeated"`
	// The top 100 in-flight bottlenecks sorted by IdleSec in descending order.
	Stuck []*RLFlowStuckItem `json:"Stuck,omitempty" xml:"Stuck,omitempty" type:"Repeated"`
	// The total statistics.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// {\"Sampled\": 0, \"Uids\": 0, \"Inflight\": 0, \"Trained\": 0, \"Trajs\": 0, \"Rewarded\": 0}
	Totals *RLFlowTotals `json:"Totals,omitempty" xml:"Totals,omitempty"`
	// The percentile statistics for the duration in seconds of eight stages.
	Transitions []*RLFlowTransition `json:"Transitions,omitempty" xml:"Transitions,omitempty" type:"Repeated"`
	// The generation turn distribution.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// {\"Count\": 0, \"Max\": None, \"Avg\": None, \"P50\": None, \"P90\": None}
	Turns *RLFlowTurns `json:"Turns,omitempty" xml:"Turns,omitempty"`
	// The oversampling waste.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// {\"UsefulSec\": 0}
	Waste *RLFlowWaste `json:"Waste,omitempty" xml:"Waste,omitempty"`
}

func (s GetRLFlowAnalysisResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetRLFlowAnalysisResponseBody) GoString() string {
	return s.String()
}

func (s *GetRLFlowAnalysisResponseBody) GetEvalOnly() *bool {
	return s.EvalOnly
}

func (s *GetRLFlowAnalysisResponseBody) GetFound() *bool {
	return s.Found
}

func (s *GetRLFlowAnalysisResponseBody) GetFunnel() []*RLFlowFunnelStage {
	return s.Funnel
}

func (s *GetRLFlowAnalysisResponseBody) GetInflightByMilestone() []*RLFlowMilestoneCount {
	return s.InflightByMilestone
}

func (s *GetRLFlowAnalysisResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetRLFlowAnalysisResponseBody) GetMegaStepOffset() *int64 {
	return s.MegaStepOffset
}

func (s *GetRLFlowAnalysisResponseBody) GetNowMs() *int64 {
	return s.NowMs
}

func (s *GetRLFlowAnalysisResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetRLFlowAnalysisResponseBody) GetSankey() *RLFlowSankey {
	return s.Sankey
}

func (s *GetRLFlowAnalysisResponseBody) GetStepSource() *string {
	return s.StepSource
}

func (s *GetRLFlowAnalysisResponseBody) GetSteps() []*RLFlowStep {
	return s.Steps
}

func (s *GetRLFlowAnalysisResponseBody) GetStuck() []*RLFlowStuckItem {
	return s.Stuck
}

func (s *GetRLFlowAnalysisResponseBody) GetTotals() *RLFlowTotals {
	return s.Totals
}

func (s *GetRLFlowAnalysisResponseBody) GetTransitions() []*RLFlowTransition {
	return s.Transitions
}

func (s *GetRLFlowAnalysisResponseBody) GetTurns() *RLFlowTurns {
	return s.Turns
}

func (s *GetRLFlowAnalysisResponseBody) GetWaste() *RLFlowWaste {
	return s.Waste
}

func (s *GetRLFlowAnalysisResponseBody) SetEvalOnly(v bool) *GetRLFlowAnalysisResponseBody {
	s.EvalOnly = &v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetFound(v bool) *GetRLFlowAnalysisResponseBody {
	s.Found = &v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetFunnel(v []*RLFlowFunnelStage) *GetRLFlowAnalysisResponseBody {
	s.Funnel = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetInflightByMilestone(v []*RLFlowMilestoneCount) *GetRLFlowAnalysisResponseBody {
	s.InflightByMilestone = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetJobId(v string) *GetRLFlowAnalysisResponseBody {
	s.JobId = &v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetMegaStepOffset(v int64) *GetRLFlowAnalysisResponseBody {
	s.MegaStepOffset = &v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetNowMs(v int64) *GetRLFlowAnalysisResponseBody {
	s.NowMs = &v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetRequestId(v string) *GetRLFlowAnalysisResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetSankey(v *RLFlowSankey) *GetRLFlowAnalysisResponseBody {
	s.Sankey = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetStepSource(v string) *GetRLFlowAnalysisResponseBody {
	s.StepSource = &v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetSteps(v []*RLFlowStep) *GetRLFlowAnalysisResponseBody {
	s.Steps = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetStuck(v []*RLFlowStuckItem) *GetRLFlowAnalysisResponseBody {
	s.Stuck = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetTotals(v *RLFlowTotals) *GetRLFlowAnalysisResponseBody {
	s.Totals = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetTransitions(v []*RLFlowTransition) *GetRLFlowAnalysisResponseBody {
	s.Transitions = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetTurns(v *RLFlowTurns) *GetRLFlowAnalysisResponseBody {
	s.Turns = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) SetWaste(v *RLFlowWaste) *GetRLFlowAnalysisResponseBody {
	s.Waste = v
	return s
}

func (s *GetRLFlowAnalysisResponseBody) Validate() error {
	if s.Funnel != nil {
		for _, item := range s.Funnel {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.InflightByMilestone != nil {
		for _, item := range s.InflightByMilestone {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Sankey != nil {
		if err := s.Sankey.Validate(); err != nil {
			return err
		}
	}
	if s.Steps != nil {
		for _, item := range s.Steps {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Stuck != nil {
		for _, item := range s.Stuck {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Totals != nil {
		if err := s.Totals.Validate(); err != nil {
			return err
		}
	}
	if s.Transitions != nil {
		for _, item := range s.Transitions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Turns != nil {
		if err := s.Turns.Validate(); err != nil {
			return err
		}
	}
	if s.Waste != nil {
		if err := s.Waste.Validate(); err != nil {
			return err
		}
	}
	return nil
}
