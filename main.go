package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	charSprites []*ebiten.Image // кэшированные картинки для каждого символа ASCII
	time        float64       // счётчик времени для волн ветра и пульсации
	eyeOffX     float64       // текущий сдвиг зрачка по X
	eyeOffY     float64       // текущий сдвиг зрачка по Y
	blink       float64       // степень закрытия века при моргании (от 0 до 1)
	blinking    bool          // флаг моргает ли глаз щас
	asciiMode   bool          // режим ASCII-арта из символов (переключается на Space)
	sceneLayer  *ebiten.Image // полный кадр глаза 1920x1080
	glowLayer   *ebiten.Image // отдельный слой для неонового свечения (BlendLighter)
	asciiCanvas *ebiten.Image // уменьшенный холст 384x154 для чтения цветов символов
	asciiPixels []byte        // буфер пикселей RGBA для ASCII-сетки
}

func (g *Game) Update() error {
	// переключение между обычным глазом и цветным ASCII на ПРОБЕЛ
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.asciiMode = !g.asciiMode
	}

	// скорость ветра
	g.time += 0.045

	// текущие корды мыши
	mx, my := ebiten.CursorPosition()

	// вектор от центра экрана к курсору
	dx := float64(mx) - float64(screenWidth)/2
	dy := float64(my) - float64(screenHeight)/2

	// максимальное смещение зрачка
	dist := math.Hypot(dx, dy)
	maxOffset := 60.0
	if dist > maxOffset {
		dx = dx / dist * maxOffset
		dy = dy / dist * maxOffset
	}

	// двигаем зрачок к мышке 
	g.eyeOffX += (dx - g.eyeOffX) * 0.045
	g.eyeOffY += (dy - g.eyeOffY) * 0.045

	// моргание на ЛКМ
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && !g.blinking && g.blink == 0 {
		g.blinking = true
	}
	if g.blinking {
		g.blink += 0.06 // скорость закрытия века
		if g.blink >= 1.0 {
			g.blink = 1.0
			g.blinking = false
		}
	} else if g.blink > 0 {
		g.blink -= 0.05 // скорость открытия века
		if g.blink < 0 {
			g.blink = 0
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// инициализируем рабочие слои при первом запуске
	if g.sceneLayer == nil {
		g.sceneLayer = ebiten.NewImage(screenWidth, screenHeight)
		g.glowLayer = ebiten.NewImage(screenWidth, screenHeight)
		g.asciiCanvas = ebiten.NewImage(asciiCols, asciiRows)
		g.asciiPixels = make([]byte, asciiCols*asciiRows*4)
		g.asciiMode = true // сразу запускаем в режиме цветного ASCII

		// набор символов 
		const chars = ` .':,;Il!i><~+_-?][}{1)(|/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$`
		g.charSprites = make([]*ebiten.Image, len(chars))
		for i, ch := range chars {
			img := ebiten.NewImage(8, 14)
			ebitenutil.DebugPrintAt(img, string(ch), 1, -1)
			g.charSprites[i] = img
		}
	}
	g.sceneLayer.Clear()
	g.glowLayer.Clear()

	// заливка склер 
	g.sceneLayer.Fill(color.RGBA{R: 18, G: 14, B: 16, A: 255})

	cx := float32(screenWidth / 2)  // ЦЕНТР ГЛАЗНИЦЫ ПО X
	cy := float32(screenHeight / 2) // ЦЕНТР ГЛАЗНИЦЫ ПО Y

	px := cx + float32(g.eyeOffX) // ПОДВИЖНЫЙ ЦЕНТР ЗРАЧКА ПО X (следит за мышкой)
	py := cy + float32(g.eyeOffY) // ПОДВИЖНЫЙ ЦЕНТР ЗРАЧКА ПО Y (следит за мышкой)

	// ОБЪЁМНАЯ СКЛЕРА 
	for i := 0; i < 22; i++ {
		r := float32(520 - i*18)
		vector.FillCircle(g.sceneLayer, cx, cy, r, color.RGBA{R: 4, G: 2, B: 2, A: 11}, true)
	}

	// КАПИЛЯРЫ 
	rng := rand.New(rand.NewSource(105))
	for v := 0; v < 12; v++ {
		angle := float64(v)*(2*math.Pi/12) + (rng.Float64()-0.5)*0.3
		currX, currY := px, py

		for s := 0; s < 17; s++ {
			angle += (rng.Float64() - 0.5) * 1.1
			stepLen := float32(18 + rng.Float64()*22)
			nextX := currX + stepLen*float32(math.Cos(angle))
			nextY := currY + stepLen*float32(math.Sin(angle))

			thickness := float32(2.4 - float64(s)*0.11)
			if thickness < 0.7 {
				thickness = 0.7
			}

			if rng.Float64() > 0.18 {
				vector.StrokeLine(g.sceneLayer, currX, currY, nextX, nextY, thickness, color.RGBA{R: 235, G: 15, B: 15, A: 220}, true)
			}

			if s > 2 && rng.Float64() < 0.38 {
				branchAngle := angle + (rng.Float64()-0.5)*1.4
				bx := nextX + 28*float32(math.Cos(branchAngle))
				by := nextY + 28*float32(math.Sin(branchAngle))
				vector.StrokeLine(g.sceneLayer, nextX, nextY, bx, by, thickness*0.65, color.RGBA{R: 210, G: 15, B: 15, A: 170}, true)
			}
			currX, currY = nextX, nextY
		}
	}	// ЗРАЧОК 
	for i := 0; i < 40; i++ {
		radius := float32(190 - i*3)
		vector.FillCircle(g.glowLayer, px, py, radius, color.RGBA{R: 15, G: 0, B: 0, A: 18}, true)
	}

	// Основная радужка
	vector.FillCircle(g.sceneLayer, px, py, 56, color.RGBA{R: 255, G: 10, B: 5, A: 255}, true)
	vector.FillCircle(g.glowLayer, px, py, 58, color.RGBA{R: 240, G: 15, B: 5, A: 170}, true)

	// Сердцевина зрачка
	vector.FillCircle(g.sceneLayer, px, py, 24, color.RGBA{R: 65, G: 5, B: 8, A: 255}, true)

	// Светящееся разрывное кольцо
	for a := 0.0; a < 2*math.Pi; a += 0.04 {
		if math.Sin(a*3)+math.Cos(a*5) > -0.35 {
			rx := px + 28*float32(math.Cos(a))
			ry := py + 28*float32(math.Sin(a))
			vector.FillCircle(g.glowLayer, rx, ry, 2.8, color.RGBA{R: 255, G: 230, B: 230, A: 245}, true)
		}
	}

	// ВЕКИ И КОЖА 
	skinColor := color.RGBA{R: 252, G: 242, B: 235, A: 255}
	lashColor := color.RGBA{R: 18, G: 14, B: 18, A: 255}

	// координаты уголков глаза
	leftX, leftY := cx-460, cy+40
	rightX, rightY := cx+480, cy-10

	// расчёт закрытия век при моргании
	blinkOffset := float32(g.blink)
	topCtrlY := (cy - 680) + blinkOffset*700
	botCtrlY := (cy + 610) - blinkOffset*590

	//слезник 
	vector.FillCircle(g.sceneLayer, leftX+26, leftY-2, 28, color.RGBA{R: 238, G: 185, B: 185, A: 255}, true)

	// ВЕРХНЯЯ ЧАСТЬ КОЖИ
	var topSkin vector.Path
	topSkin.MoveTo(0, 0)
	topSkin.LineTo(float32(screenWidth), 0)
	topSkin.LineTo(float32(screenWidth), rightY)
	topSkin.LineTo(rightX, rightY)
	topSkin.QuadTo(cx+10, topCtrlY, leftX, leftY)
	topSkin.LineTo(0, leftY)
	topSkin.Close()
	vector.FillPath(g.sceneLayer, &topSkin, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(skinColor)})

	// НИЖНЯЯ ЧАСТЬ КОЖИ
	var botSkin vector.Path
	botSkin.MoveTo(0, float32(screenHeight))
	botSkin.LineTo(float32(screenWidth), float32(screenHeight))
	botSkin.LineTo(float32(screenWidth), rightY)
	botSkin.LineTo(rightX, rightY)
	botSkin.QuadTo(cx-10, botCtrlY, leftX, leftY)
	botSkin.LineTo(0, leftY)
	botSkin.Close()
	vector.FillPath(g.sceneLayer, &botSkin, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(skinColor)})

	// ТОЛСТАЯ ЧЁРНАЯ ЛИНИЯ ВЕРХНЕГО И НИЖНЕГО ВЕКА
	var upperLid vector.Path
	upperLid.MoveTo(leftX-10, leftY+5)
	upperLid.QuadTo(cx+10, topCtrlY, rightX+20, rightY-15)
	vector.StrokePath(g.sceneLayer, &upperLid, &vector.StrokeOptions{Width: 22, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(lashColor)})

	var lowerLid vector.Path
	lowerLid.MoveTo(leftX, leftY)
	lowerLid.QuadTo(cx-10, botCtrlY, rightX, rightY)
	vector.StrokePath(g.sceneLayer, &lowerLid, &vector.StrokeOptions{Width: 13, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(lashColor)})

	// СКЛАДКИ НА КОЖЕ И РЕСНИЧКИ СЛЕВА
	var topCrease vector.Path
	topCrease.MoveTo(leftX-30, leftY-80)
	topCrease.QuadTo(cx-190, cy-410, cx-40, cy-350)
	vector.StrokePath(g.sceneLayer, &topCrease, &vector.StrokeOptions{Width: 4}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(color.RGBA{R: 195, G: 165, B: 155, A: 210})})

	vector.StrokeLine(g.sceneLayer, leftX+25, leftY-90, leftX+70, leftY-135, 3.5, lashColor, true)
	vector.StrokeLine(g.sceneLayer, leftX+70, leftY-135, leftX+125, leftY-165, 3.0, lashColor, true)

	var botCrease vector.Path
	botCrease.MoveTo(leftX+55, leftY+150)
	botCrease.QuadTo(cx-160, cy+330, cx-40, cy+350)
	vector.StrokePath(g.sceneLayer, &botCrease, &vector.StrokeOptions{Width: 4}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(color.RGBA{R: 195, G: 165, B: 155, A: 190})})

	// тонкие сосудики на коже снизу 
	vector.StrokeLine(g.sceneLayer, cx+200, cy+270, cx+300, cy+390, 2.0, color.RGBA{R: 190, G: 25, B: 25, A: 210}, true)
	vector.StrokeLine(g.sceneLayer, cx+300, cy+390, cx+410, cy+480, 1.4, color.RGBA{R: 190, G: 25, B: 25, A: 180}, true)
	vector.StrokeLine(g.sceneLayer, cx+300, cy+390, cx+280, cy+500, 1.3, color.RGBA{R: 190, G: 25, B: 25, A: 170}, true)
	vector.StrokeLine(g.sceneLayer, cx+270, cy+245, cx+440, cy+340, 1.8, color.RGBA{R: 190, G: 25, B: 25, A: 190}, true)

	// МОЩНЫЙ БЛИК
	if g.blink < 0.85 {
		for i := 0; i < 36; i++ {
			w := float32(1920 - i*28)
			h := float32(72 - i*2)
			if h < 2 {
				h = 2
			}
			vector.FillRect(g.glowLayer, px-w/2, py-h/2, w, h, color.RGBA{R: 18, G: 0, B: 0, A: 20}, true)
		}

		pulseW := float32(1600 + math.Sin(g.time*2)*50)
		vector.FillRect(g.glowLayer, px-pulseW/2, py-2, pulseW, 4, color.RGBA{R: 255, G: 220, B: 220, A: 235}, true)

		// овальные блики по бокам
		for i := 0; i < 6; i++ {
			w := float32(76 - i*9)
			h := 14 - float32(i)*1.8
			vector.FillRect(g.glowLayer, px-95-w/2, py+12-h/2, w, h, color.RGBA{R: 255, G: 245, B: 245, A: 110}, true)
			vector.FillRect(g.glowLayer, px+95-w/2, py+12-h/2, w, h, color.RGBA{R: 255, G: 245, B: 245, A: 110}, true)
		}

		vector.FillCircle(g.glowLayer, px-36, py+30, 7.5, color.RGBA{R: 255, G: 245, B: 245, A: 250}, true)
	}

	// СЛОЙ СВЕЧЕНИЯ  В РЕЖИМЕ BlendLighter
	glowOpts := &ebiten.DrawImageOptions{}
	glowOpts.Blend = ebiten.BlendLighter
	g.sceneLayer.DrawImage(g.glowLayer, glowOpts)
	// ВОЛОСЫ 
	hairDark := color.RGBA{R: 18, G: 15, B: 20, A: 255}
	hairHighlight := color.RGBA{R: 48, G: 44, B: 52, A: 255}

	// боковые пряди
	var leftSide vector.Path
	leftSide.MoveTo(0, 0)
	leftSide.LineTo(240, 0)
	leftSide.QuadTo(120, cy, 180, float32(screenHeight))
	leftSide.LineTo(0, float32(screenHeight))
	leftSide.Close()
	vector.FillPath(g.sceneLayer, &leftSide, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(hairDark)})

	var rightSide vector.Path
	rightSide.MoveTo(float32(screenWidth), 0)
	rightSide.LineTo(float32(screenWidth)-260, 0)
	rightSide.QuadTo(float32(screenWidth)-130, cy-60, float32(screenWidth)-190, float32(screenHeight))
	rightSide.LineTo(float32(screenWidth), float32(screenHeight))
	rightSide.Close()
	vector.FillPath(g.sceneLayer, &rightSide, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(hairDark)})

	// рисование острых  прядей чёлки
	drawBangStrand := func(rootX, width, tipX, tipY, curveOffset, phase float32) {
		windSway := float32(math.Sin(g.time*0.7+float64(phase))*11.0) - float32(g.eyeOffX)*0.08
		tx := tipX + windSway

		var strand vector.Path
		strand.MoveTo(rootX-width/2, 0)
		strand.LineTo(rootX+width/2, 0)
		strand.QuadTo(rootX+width*0.25+curveOffset, tipY*0.55, tx, tipY)
		strand.QuadTo(rootX-width*0.25+curveOffset, tipY*0.55, rootX-width/2, 0)
		strand.Close()
		vector.FillPath(g.sceneLayer, &strand, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(hairDark)})

		var highlight vector.Path
		highlight.MoveTo(rootX, 15)
		highlight.QuadTo(rootX+curveOffset*0.8, tipY*0.5, tx-windSway*0.3, tipY*0.75)
		vector.StrokePath(g.sceneLayer, &highlight, &vector.StrokeOptions{Width: 6, LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleFromRGBA(hairHighlight)})
	}

	// пряди чёлки сверху и по бокам
	drawBangStrand(cx-680, 260, cx-620, cy+280, -40, 0.0) // дальняя левая прядь
	drawBangStrand(cx-460, 220, cx-490, cy-140, -30, 0.7) // левая прядь над уголком
	drawBangStrand(cx-260, 200, cx-290, cy-220, -25, 1.4) // левая прядь чёлки
	drawBangStrand(cx-50, 220, cx-110, cy-245, -35, 2.1)  // центральная прядь
	drawBangStrand(cx+180, 250, cx+110, cy-200, -30, 2.8) // правая прядь чёлки
	drawBangStrand(cx+580, 340, cx+610, cy+210, 35, 3.5)  // дальняя правая прядь

	// ВЫВОД НА ЭКРАН
	if !g.asciiMode {
		screen.DrawImage(g.sceneLayer, nil)
		return
	}

	// заливаем экран чёрным фоном
	screen.Fill(color.RGBA{R: 5, G: 5, B: 7, A: 255})

	// сжимаем полный кадр в сетку 
	g.asciiCanvas.Clear()
	scaleOpts := &ebiten.DrawImageOptions{}
	scaleOpts.GeoM.Scale(float64(asciiCols)/float64(screenWidth), float64(asciiRows)/float64(screenHeight))
	g.asciiCanvas.DrawImage(g.sceneLayer, scaleOpts)

	// читаем пиксели уменьшенной картинки в массив байтов RGBA
	g.asciiCanvas.ReadPixels(g.asciiPixels)

	// проходим по каждой ячейке сетки и рисуем ЦВЕТНОЙ символ 
	for row := 0; row < asciiRows; row++ {
		for col := 0; col < asciiCols; col++ {
			idx := (row*asciiCols + col) * 4
			r := g.asciiPixels[idx]
			gVal := g.asciiPixels[idx+1]
			b := g.asciiPixels[idx+2]

			cr, cg, cb := float32(r)/255.0, float32(gVal)/255.0, float32(b)/255.0
			isRedGlow := cr > cg*1.4 && cr > cb*1.4

			// считаем приоритетную яркость -  красным пикселям даём максимальный вес, чтобы зрачок и луч рисовались самыми жирными символами
			var brightness int
			if isRedGlow {
				brightness = int(math.Min(255, float64(r)*1.25))
			} else {
				brightness = (int(r)*299 + int(gVal)*587 + int(b)*114) / 1000
			}

		charIdx := brightness * (len(g.charSprites) - 1) / 255
			if charIdx == 0 {
				continue
			}

			// дискретный тик времени (11 в секнгуду)
			tick := int(g.time * 4.0)

			// быстрый хаотичный шум 
			hash := math.Sin(float64(col)*12.9898+float64(row)*78.233+float64(tick)*37.719) * 43758.5453
			noise := hash - math.Floor(hash)

			// хаотичное движение
			flicker := int((noise - 0.5) * 9.0)
			charIdx += flicker
			if charIdx < 1 {
				charIdx = 1
			} else if charIdx >= len(g.charSprites) {
				charIdx = len(g.charSprites) - 1
			}


			opts := &ebiten.DrawImageOptions{}
			opts.GeoM.Scale(0.75, 0.65)
			opts.GeoM.Translate(float64(col*cellW), float64(row*cellH))

			if isRedGlow {
				// усиливаем красный неон 
				cr = float32(math.Min(1.0, float64(cr)*1.6))
				opts.ColorScale.Scale(cr, cg*0.6, cb*0.6, 1.0)
				opts.Blend = ebiten.BlendLighter
			} else {
				// пришлушение кожи
				opts.ColorScale.Scale(cr*0.58, cg*0.56, cb*0.58, 1.0)
			}

			screen.DrawImage(g.charSprites[charIdx], opts)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

const (
	screenWidth  = 1920
	screenHeight = 1080
	cellW        = 5                    // ширина ячейки символа (384 столбца)
	cellH        = 7                    // высота ячейки символа (154 строки)
	asciiCols    = screenWidth / cellW  // 384 символа по ширине
	asciiRows    = screenHeight / cellH // 154 строки по высоте
)

func main() {
	//разрешение картинки 
	ebiten.SetWindowSize(screenWidth, screenHeight)
	//название окна
	ebiten.SetWindowTitle("GhoulEye ASCII")
	//цикл 
	if err := ebiten.RunGame(&Game{}); err != nil {
		panic(err)
	}
}
// форматирование цвета
func colorScaleFromRGBA(c color.RGBA) ebiten.ColorScale {
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	return cs
}

