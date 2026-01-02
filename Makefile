APP_NAME=LedFx
APP_BUNDLE=$(APP_NAME).app
APP_CONTENTS=$(APP_BUNDLE)/Contents
APP_MACOS=$(APP_CONTENTS)/MacOS
APP_RESOURCES=$(APP_CONTENTS)/Resources

all: build bundle

build:
	go build -o $(APP_NAME)App main.go

bundle:
	mkdir -p $(APP_MACOS)
	mkdir -p $(APP_RESOURCES)
	mv $(APP_NAME)App $(APP_MACOS)/
	cp Info.plist $(APP_CONTENTS)/
	# If we had an icns file, we would copy it to resources
	# cp icon.icns $(APP_RESOURCES)/

clean:
	rm -rf $(APP_BUNDLE)
	rm -f $(APP_NAME)App
