GREPPED = $(shell grep -sao jetson /proc/device-tree/compatible)
ifneq ("$(strip $(GREPPED))", "")
   $(info Nvidia Jetson Detected)
   SERVER_DEB_PLATFORM = jetson
else ifneq ("$(wildcard /etc/rpi-issue)","")
   $(info Raspberry Pi Detected)
   SERVER_DEB_PLATFORM = pi
else
   SERVER_DEB_PLATFORM = generic
endif
SERVER_DEB_VER = 0.5

deb-server: buf-go server
	rm -rf etc/packaging/work/
	mkdir etc/packaging/work/
	cp -r etc/packaging/aegn-server-$(SERVER_DEB_VER)/ etc/packaging/work/aegn-server-$(SERVER_DEB_PLATFORM)-$(SERVER_DEB_VER)/
	install -D $(BIN_OUTPUT_PATH)/server etc/packaging/work/aegn-server-$(SERVER_DEB_PLATFORM)-$(SERVER_DEB_VER)/usr/bin/aegn-server
	cd etc/packaging/work/aegn-server-$(SERVER_DEB_PLATFORM)-$(SERVER_DEB_VER)/ \
	&& sed -i "s/aegn-server/aegn-server-$(SERVER_DEB_PLATFORM)/g" debian/control debian/changelog \
	&& sed -i "s/aegn-camera-servers/aegn-camera-servers-$(SERVER_DEB_PLATFORM)/g" debian/control \
	&& dch --force-distribution -D aegn -v $(SERVER_DEB_VER)+`date -u '+%Y%m%d%H%M'` "Auto-build from commit `git log --pretty=format:'%h' -n 1`" \
	&& dpkg-buildpackage -us -uc -b

deb-install: deb-server
	sudo dpkg -i etc/packaging/work/aegn-server-$(SERVER_DEB_PLATFORM)_$(SERVER_DEB_VER)+*.deb

appimage: buf-go server
	cd etc/packaging/appimages && appimage-builder --recipe aegn-server-`uname -m`.yml
	mkdir -p etc/packaging/appimages/deploy/
	mv etc/packaging/appimages/*.AppImage* etc/packaging/appimages/deploy/
	chmod 755 etc/packaging/appimages/deploy/*.AppImage

# AppImage packaging targets run in canon docker
appimage-multiarch: appimage-amd64 appimage-arm64

appimage-amd64:
	docker run --platform linux/amd64 -v$(shell pwd):/host --workdir /host --rm -ti ghcr.io/aegonrobotics/canon:amd64-cache $(ENTRYCMD) make appimage

appimage-arm64:
	docker run --platform linux/arm64 -v$(shell pwd):/host --workdir /host --rm -ti ghcr.io/aegonrobotics/canon:arm64-cache $(ENTRYCMD) make appimage

appimage-deploy:
	gsutil -m -h "Cache-Control: no-cache" cp etc/packaging/appimages/deploy/* gs://packages.aegn.com/apps/aegn-server/

