#!/usr/bin/env bash

tag='v0.1.0'
prefix='github.com/composed-ch/cloud-castle-backend/cmd'

for binary in add-api-key cloud-castle instance-shutdown postmark-email register-group register-user update-password
do
	url="${prefix}/${binary}@${tag}"
	go install "${url}"
	echo "installed ${url}"
done

