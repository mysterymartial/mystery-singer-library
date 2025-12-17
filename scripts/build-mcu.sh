#!/bin/bash

# Build MCU firmware for different targets

TARGET=$1

if [ -z "$TARGET" ]; then
    echo "Usage: $0 <target>"
    echo "Targets: arduino, pico, esp32, stm32"
    exit 1
fi

case $TARGET in
    arduino)
        echo "Building for Arduino..."
        tinygo build -target=arduino -o firmware.hex ./examples/arduino/mcu_sign.go
        ;;
    pico)
        echo "Building for Raspberry Pi Pico..."
        tinygo build -target=pico -o firmware.uf2 ./examples/pico/mcu_sign.go
        ;;
    esp32)
        echo "Building for ESP32..."
        tinygo build -target=esp32 -o firmware.bin ./examples/esp32/mcu_sign.go
        ;;
    stm32)
        echo "Building for STM32..."
        tinygo build -target=stm32f103xx -o firmware.bin ./examples/stm32/mcu_sign.go
        ;;
    *)
        echo "Unknown target: $TARGET"
        exit 1
        ;;
esac

echo "Build complete!"










