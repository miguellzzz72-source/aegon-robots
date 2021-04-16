

robot-start:
	-sudo rm /etc/systemd/system/aegnrobot.service
	sudo ln -s `pwd`/aegnrobot.service /etc/systemd/system/
	sudo systemctl enable aegnrobot
	sudo systemctl start aegnrobot

ln-server:
	sudo ln -s `pwd`/../bin/Linux-aarch64/server /usr/local/bin/aegnserver


