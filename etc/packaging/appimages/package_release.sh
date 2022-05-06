#!/bin/bash
set -e

# This is a helper script to determine if the current git commit constitutes a new release.
# Specifically, is it tagged in the format "v1.2.3" and a higher version than any other tags.
# It then creates stable and v1.2.3 appimages.

CUR_TAG=`git tag --points-at | sort -Vr | head -n1`
if [[ $CUR_TAG =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
then
	NEWEST_TAG=`git tag -l "v*.*.*" | sort -Vr | head -n1`
	if [[ $CUR_TAG == $NEWEST_TAG ]]
	then
		sed -E "s/([- ])latest/\1stable/g" aegn-server-latest-`uname -m`.yml > aegn-server-stable-`uname -m`.yml
		sed -E "s/([- ])latest/\1$CUR_TAG/g" aegn-server-latest-`uname -m`.yml > aegn-server-$CUR_TAG-`uname -m`.yml
		appimage-builder --recipe aegn-server-stable-`uname -m`.yml
		appimage-builder --recipe aegn-server-$CUR_TAG-`uname -m`.yml
		rm aegn-server-stable-`uname -m`.yml aegn-server-$CUR_TAG-`uname -m`.yml
	fi
fi
