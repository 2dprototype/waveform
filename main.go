package main

import (
	"fmt"
	"math"
	"os"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
	"github.com/gonutz/wui/v2"
)

var streamer beep.StreamSeekCloser
var format beep.Format
var isPlaying = false
var isPaused = true
// var seekPosition = 0
var zoomLevel float64 = 1.0
var zoomOffset float64 = 0.0
var currentMouseButton wui.MouseButton
var isMouseDown = false
var waveformData []float64
var samples []float64
var duration time.Duration

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: audiomod <mp3/wav>")
		return
	}
	filePath := os.Args[1]

	var err error
	samples, duration, err = loadAudioFile(filePath)
	if err != nil {
		fmt.Printf("Error loading audio file: %v\n", err)
		return
	}
	defer streamer.Close()
	streamer.Seek(0)

	windowFont, _ := wui.NewFont(wui.FontDesc{
		Name:   "Tahoma",
		Height: -11,
	})

	window := wui.NewWindow()
	window.SetInnerPosition(200, 80)
	window.SetInnerWidth(600)
	window.SetInnerHeight(350)
	window.SetHasMaxButton(false)
	window.SetResizable(false)
	window.SetFont(windowFont)
	window.SetTitle(filePath)

	paintBox := wui.NewPaintBox()
	paintBox.SetBounds(0, 0, window.Width()-16, 300)
	window.Add(paintBox)

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
	playButton := wui.NewButton()
	playButton.SetBounds(10, 310, 80, 30)
	playButton.SetText("Play")
	playButton.SetOnClick(func() {
		if !isPlaying {
			isPlaying = true
			isPaused = false
			playButton.SetText("Pause")
			go func() {
				if streamer.Position() == streamer.Len() {
					streamer.Seek(0)
				}
				speaker.Play(beep.Seq(streamer, beep.Callback(func() {
					isPlaying = false
					isPaused = true
					playButton.SetText("Play")
				})))
				for isPlaying {
					paintBox.Paint()
				}
			}()
		} else if isPaused {
			isPaused = false
			speaker.Unlock()
			playButton.SetText("Pause")
		} else if isPlaying && !isPaused {
			isPaused = true
			speaker.Lock()
			playButton.SetText("Resume")
		}
	})

	zoomInButton := wui.NewButton()
	zoomInButton.SetBounds(100, 310, 80, 30)
	zoomInButton.SetText("Zoom In")
	zoomInButton.SetOnClick(func() {
		zoomLevel *= 1.2
		// zoomOffset = math.Min(zoomOffset, 1.0-(1.0/zoomLevel))
		waveformData = computeWaveform(samples, paintBox.Width())
		paintBox.Paint()
	})

	zoomOutButton := wui.NewButton()
	zoomOutButton.SetBounds(190, 310, 80, 30)
	zoomOutButton.SetText("Zoom Out")
	zoomOutButton.SetOnClick(func() {
		zoomLevel /= 1.2
		// zoomOffset = math.Max(zoomOffset, 0.0)
		waveformData = computeWaveform(samples, paintBox.Width())
		paintBox.Paint()
	})

	// moveLeftButton := wui.NewButton()
	// moveLeftButton.SetBounds(280, 310, 80, 30)
	// moveLeftButton.SetText("Move Left")
	// moveLeftButton.SetOnClick(func() {
		// zoomOffset += float64(paintBox.Width()) / zoomLevel / 10
		// // zoomOffset = math.Max(zoomOffset, 0.0)
		// waveformData = computeWaveform(samples, paintBox.Width())
		// paintBox.Paint()
	// })

	// moveRightButton := wui.NewButton()
	// moveRightButton.SetBounds(370, 310, 80, 30)
	// moveRightButton.SetText("Move Right")
	// moveRightButton.SetOnClick(func() {
		// zoomOffset -= float64(paintBox.Width()) / zoomLevel / 10
		// // zoomOffset = math.Min(zoomOffset, float64(len(samples))-float64(paintBox.Width())/zoomLevel)
		// waveformData = computeWaveform(samples, paintBox.Width())
		// paintBox.Paint()
	// })

	window.Add(playButton)
	window.Add(zoomInButton)
	window.Add(zoomOutButton)
	// window.Add(moveLeftButton)
	// window.Add(moveRightButton)

	waveformData = computeWaveform(samples, paintBox.Width())

	paintBox.SetOnPaint(func(canvas *wui.Canvas) {
		width, height := paintBox.Width(), paintBox.Height()
		centerY := height / 2

		canvas.FillRect(0, 0, width, height, wui.RGB(0, 0, 0))
		
		startBarX := int(zoomOffset) 
		endBarX := int(float64(width)*zoomLevel + zoomOffset) 
		// canvas.FillRect(startBarX, 0, endBarX, height, wui.RGB(20, 20, 20))

		if len(waveformData) == 0 {
			return
		}

		for i := 0; i < len(waveformData)-1; i++ {
			x1 := int(float64(i) / float64(len(waveformData)) * float64(width))
			y1 := centerY - int(waveformData[i]*float64(centerY))
			x2 := int(float64(i+1) / float64(len(waveformData)) * float64(width))
			y2 := centerY - int(waveformData[i+1]*float64(centerY))

			if x2 >= width {
				x2 = width - 1
			}

			amp := int((waveformData[i] + 1) * 127.5)
			color := wui.RGB(0, uint8(255-amp), 0)
			canvas.Line(x1, y1, x2, y2, color)
		}
		
		canvas.Line(startBarX, 0, startBarX, height, wui.RGB(0, 255, 0))
		canvas.Line(endBarX-1, 0, endBarX-1, height, wui.RGB(0, 255, 0))

		if duration > 0 {
			currentTime := getCurrentTime()
			progress := float64(currentTime) / float64(duration)
			progressBarWidth := int((progress * float64(width) * zoomLevel) + zoomOffset)
			// canvas.Line(progressBarWidth-1, 0, progressBarWidth-1, height, wui.RGB(0, 255, 0))
			canvas.FillRect(0, height-5, width, 5, wui.RGB(50, 50, 50))
			canvas.FillRect(0, height-5, progressBarWidth, 5, wui.RGB(0, 255, 0))
			// canvas.FillRect(progressBarWidth, height-5, width, 5, wui.RGB(50, 50, 50))
		}
	})
	
	var lastMouseX int

	paintBox.SetOnMouseMove(func(x, y int) {
		if isMouseDown && currentMouseButton == wui.MouseButtonLeft {
			if y > paintBox.Height()-8 {
				progress := (float64(x) - zoomOffset) / float64(paintBox.Width())
				progressWidth := (progress * (float64(duration) / zoomLevel))
				newPos := time.Duration(progressWidth)
				seekPosition := format.SampleRate.N(newPos)
				if seekPosition < streamer.Len() {
					if isPlaying && !isPaused {
						speaker.Lock()
						streamer.Seek(seekPosition)
						speaker.Unlock()
					} else if isPaused {
						streamer.Seek(seekPosition)
					}
				}
			} else {
				zoomOffset += float64(x - lastMouseX ) 
				waveformData = computeWaveform(samples, paintBox.Width())
				lastMouseX = x 
			}
			paintBox.Paint()
		}
	})

	window.SetOnMouseDown(func(mb wui.MouseButton, x int, _ int) {
		currentMouseButton = mb
		isMouseDown = true
		lastMouseX = x
	})

	window.SetOnMouseUp(func(mb wui.MouseButton, _ int, _ int) {
		currentMouseButton = mb
		isMouseDown = false
	})

	window.Show()
}

func loadAudioFile(filePath string) ([]float64, time.Duration, error) {
	fmt.Println("Loading Audio File...")
	f, err := os.Open(filePath)
	if err != nil {
		return nil, 0, err
	}

	switch ext := fileExtension(filePath); ext {
	case ".wav":
		fmt.Println("Decoding WAV...")
		streamer, format, err = wav.Decode(f)
	case ".mp3":
		fmt.Println("Decoding MP3...")
		streamer, format, err = mp3.Decode(f)
	default:
		return nil, 0, fmt.Errorf("unsupported file format: %s", ext)
	}
	if err != nil {
		return nil, 0, err
	}

	duration := format.SampleRate.D(streamer.Len())

	samples := make([]float64, 0)
	buffer := make([][2]float64, 1024)

	for {
		n, ok := streamer.Stream(buffer)
		if !ok {
			break
		}
		for i := 0; i < n; i++ {
			samples = append(samples, buffer[i][0])
		}
	}

	return samples, duration, nil
}

func fileExtension(filePath string) string {
	if len(filePath) < 4 {
		return ""
	}
	return filePath[len(filePath)-4:]
}

func computeWaveform(samples []float64, canvasWidth int) []float64 {
	// fmt.Println("Computing Waveform...")
	sampleStep := int(float64(len(samples)) / (float64(canvasWidth) * zoomLevel))
	if sampleStep == 0 {
		sampleStep = 1
	}

	waveform := make([]float64, canvasWidth)
	sampleCount := len(samples)

	for i := 0; i < canvasWidth; i++ {
		start := int(float64(i)*float64(sampleStep) - zoomOffset*float64(sampleStep))
		end := start + sampleStep

		// Ensure indices are within bounds
		if start < 0 {
			start = 0
		}
		if end > sampleCount {
			end = sampleCount
		}
		if start >= sampleCount {
			break
		}

		sum := 0.0
		for j := start; j < end; j++ {
			sum += samples[j]
		}
		avg := sum / float64(end-start)
		waveform[i] = avg
	}

	maxAmplitude := 0.0
	for _, value := range waveform {
		if absValue := math.Abs(value); absValue > maxAmplitude {
			maxAmplitude = absValue
		}
	}

	if maxAmplitude == 0 {
		maxAmplitude = 1
	}

	for i := range waveform {
		waveform[i] /= maxAmplitude
	}

	return waveform
}

	
func formatDuration(d time.Duration) string {
	seconds := int(d.Seconds())
	minutes := seconds / 60
	seconds %= 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

func getCurrentTime() time.Duration {
	if streamer != nil {
		return format.SampleRate.D(streamer.Position())
	}
	return 0
}
