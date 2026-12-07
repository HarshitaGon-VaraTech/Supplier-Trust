package health

type Response struct {
	Status string `json:"status"`
}

func Check() Response {
	return Response{Status: "ok"}
}
