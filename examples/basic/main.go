package basic

import "github.com/onlyin32bit/opsocket"

type basicController struct {
	value []string
}

func (ctrl *basicController) Get(c *opsocket.Ctx, index int) (string, error) {
	return ctrl.value[index], nil
}

type setRequest struct {
	index int
	value string
}

// event implement the Event interface from opsocket
// type Event interface{
//     Name() string // the event's name to broadcast
// 	   Json() any    // event's payload in ready to sent json shit
// }
type event struct {
	payload string
}

func (e event) Name() string { return "Event" }
func (e event) Json() any    { return opsocket.Map{"payload": e.payload} } // could just return `e` if payload already had json tags `json:"key"`, or similar stuff

func (ctrl *basicController) Set(c *opsocket.Ctx, req setRequest) error {
	ctrl.value[req.index] = req.value
	c.Event(event{"this is the payload of the event"}).ToAll().Publish()
	// chainable event flow:
	// c.Event(event{"this is the payload of the event"}).ToSelf().Publish()
	// c.Event(event{"this is the payload of the event"}).ToSelf().ToID("123...").Publish()
	// c.Event(event{"this is the payload of the event"}).ToRoom("room1").Publish() // i dont like 'room' naming, might change
	return nil
}

func main() {
	s := opsocket.New(opsocket.Config{})
	s.Register(opsocket.Controller("Basic", &basicController{[]string{"value1", "value2"}}))
	s.Listen(":8067")
}
