package models

import "time"

type Msg struct {
	Date       time.Time     `json:"date"`
	Recipients RecipientsMsg `json:"recipients"`
	Message    string        `json:"message" binding:"required"`
}

type RecipientsMsg struct {
	Citys     []City      `json:"citys"`
	Branches  []Branche   `json:"branches"`
	Employees []Employee  `json:"employees"`
	Devices   []deviceMsg `json:"devices"`
}

func (m Msg) RecipientsIsEmpty() bool {

	return len(m.Recipients.Citys) == 0 &&
		len(m.Recipients.Branches) == 0 &&
		len(m.Recipients.Employees) == 0 &&
		len(m.Recipients.Devices) == 0

}

type City struct {
	Id   string `json:"id" binding:"required"`
	Name string `json:"name"`
}

func (c City) GetId() string {
	return c.Id
}

func (c City) GetDataFilterByDevice(act ActiveDevice) FilterDevices {
	return act.GetCity()
}

type Branche struct {
	Id   string `json:"id" binding:"required"`
	Name string `json:"name"`
}

func (b Branche) GetId() string {
	return b.Id
}

func (b Branche) GetDataFilterByDevice(act ActiveDevice) FilterDevices {
	return act.GetBranche()
}

type Employee struct {
	Id   string `json:"id" binding:"required"`
	Name string `json:"name"`
}

func (e Employee) GetId() string {
	return e.Id
}

func (e Employee) GetDataFilterByDevice(act ActiveDevice) FilterDevices {
	return act.GetEmployee()
}

type deviceMsg struct {
	Id string `json:"id" binding:"required"`
}

func (d deviceMsg) GetId() string {
	return d.Id
}

func (d deviceMsg) GetDataFilterByDevice(act ActiveDevice) FilterDevices {
	return act
}