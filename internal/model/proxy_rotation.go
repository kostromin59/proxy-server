package model

type ProxyRotation string

const (
	ProxyRotationNone         ProxyRotation = "none"
	ProxyRotationEveryRequest ProxyRotation = "everyRequest"
)
