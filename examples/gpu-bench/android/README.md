# Ownframe GPU bench Android app

This project wraps `examples/gpu-bench/mobile` as an Android app. It exists to run the GPU rect batcher on Android OpenGL ES: the app starts the `gpu-bench` scene in `-auto` mode, samples the batched and the legacy painters for 8 s each, and logs both averages under the `GoLog` tag.

From the repository root, bind the Go package and build the debug APK (do not export `GOWORK`):

```sh
ebitenmobile bind -target android/arm64 \
  -ldflags "-s -w -extldflags '-Wl,-z,max-page-size=16384 -Wl,-z,common-page-size=16384'" \
  -javapkg com.chinmaysawant.gpubench \
  -o examples/gpu-bench/android/gpubench/gpubench.aar ./examples/gpu-bench/mobile
(cd examples/gpu-bench/android && ./gradlew --no-daemon :app:assembleDebug)
```

Install `app/build/outputs/apk/debug/app-debug.apk` with `adb install -r`, launch it, and read the result with `adb logcat -s GoLog`. The generated AAR and Gradle outputs are ignored.
