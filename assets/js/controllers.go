package js

type Controller struct {
	Name string
	Path string
}

var PlaygroundController = Controller{
	Name: "playground",
	Path: "/assets/js/playground_controller.js",
}
