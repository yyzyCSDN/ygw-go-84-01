package model

type GateState int

const (
	GateClosed GateState = iota
	GateOpening
	GateOpen
	GateClosing
	GateFault
)

type HoistState int

const (
	HoistNormal HoistState = iota
	HoistOverload
	HoistTripped
	HoistReset
)

type FloodState int

const (
	FloodIdle FloodState = iota
	FloodSequencing
	FloodDischarging
)

type DriveDirection int

const (
	DriveClose DriveDirection = iota
	DriveOpen
)

const (
	AlarmOverload    = "overload"
	AlarmCloseFailed = "close_failed"
	AlarmFault       = "fault"
)

type Gate struct {
	ID      string
	State   GateState
	Opening int
	Manual  bool
}

type Hoist struct {
	ID           string
	State        HoistState
	Force        float64
	ForceHistory []float64
}

type OpeningSample struct {
	GateID  string
	Percent int
	At      int64
}

type Alarm struct {
	ID      string
	GateID  string
	Kind    string
	Active  bool
	Message string
	At      int64
}

type Event struct {
	Seq    int64
	Kind   string
	GateID string
	Detail string
	At     int64
	Hash   uint64
}

func (g Gate) IsOpen() bool {
	return g.State == GateOpen
}

func (g Gate) IsClosed() bool {
	return g.State == GateClosed
}

func (g Gate) IsFault() bool {
	return g.State == GateFault
}

func (g Gate) IsMoving() bool {
	return g.State == GateOpening || g.State == GateClosing
}

var gateTransitions = map[GateState][]GateState{
	GateClosed:  {GateOpening},
	GateOpening: {GateOpen, GateFault, GateClosed},
	GateOpen:    {GateClosing},
	GateClosing: {GateClosed, GateFault},
	GateFault:   {GateClosed},
}

var hoistTransitions = map[HoistState][]HoistState{
	HoistNormal:   {HoistOverload, HoistTripped},
	HoistOverload: {HoistTripped},
	HoistTripped:  {HoistReset},
	HoistReset:    {HoistNormal},
}

var floodTransitions = map[FloodState][]FloodState{
	FloodIdle:        {FloodSequencing},
	FloodSequencing:  {FloodDischarging, FloodIdle},
	FloodDischarging: {FloodIdle, FloodSequencing},
}

func CanTransitionGate(from, to GateState) bool {
	for _, next := range gateTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func CanTransitionHoist(from, to HoistState) bool {
	for _, next := range hoistTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func CanTransitionFlood(from, to FloodState) bool {
	for _, next := range floodTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func (s GateState) String() string {
	switch s {
	case GateClosed:
		return "closed"
	case GateOpening:
		return "opening"
	case GateOpen:
		return "open"
	case GateClosing:
		return "closing"
	case GateFault:
		return "fault"
	}
	return "unknown"
}

func (s HoistState) String() string {
	switch s {
	case HoistNormal:
		return "normal"
	case HoistOverload:
		return "overload"
	case HoistTripped:
		return "tripped"
	case HoistReset:
		return "reset"
	}
	return "unknown"
}

func (s FloodState) String() string {
	switch s {
	case FloodIdle:
		return "idle"
	case FloodSequencing:
		return "sequencing"
	case FloodDischarging:
		return "discharging"
	}
	return "unknown"
}

func (d DriveDirection) String() string {
	if d == DriveOpen {
		return "open"
	}
	return "close"
}
