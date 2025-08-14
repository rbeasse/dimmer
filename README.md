# Dimmer

Simple program to increase or decrease backlight brightness on a AMD Framework 13 Laptop.

## Building

```bash
go build -o dimmer .
```

## Setup

To use this tool without sudo, you need to configure udev rules to allow your user to write to brightness control files.

### Option 1: Udev Rules (Recommended)

1. Create a udev rule file:
```bash
sudo tee /etc/udev/rules.d/90-backlight.rules << EOF
RUN+="/bin/chgrp video /sys/class/backlight/amdgpu_bl1/brightness"
RUN+="/bin/chmod g+w /sys/class/backlight/amdgpu_bl1/brightness"
EOF
```

2. Add your user to the video group:
```bash
sudo usermod -a -G video $USER
```

3. Reload udev rules and reboot (or replug devices):
```bash
sudo udevadm control --reload-rules
sudo udevadm trigger
```

4. Log out and back in for group changes to take effect.

## Usage

```bash
./dimmer up    # Increase brightness by 10%
./dimmer down  # Decrease brightness by 10%
```