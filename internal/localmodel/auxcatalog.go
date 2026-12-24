package localmodel

// Downloadable local auxiliary models per class (Lucas
// 2026-12-24, M-437): the same classes OpenRouter offers can run
// on the person's own machine when the hardware allows, so Chase
// does not depend on an API or spend balance. Nothing is
// preloaded: each model downloads only after the person confirms,
// from Hugging Face, resumable, with verified license, exact size
// and SHA-256 (Download enforces all three). Engines are external
// optional binaries (llama.cpp, whisper.cpp, Piper, ONNX) invoked
// by Chase, never CGO inside the Go binary, so portability and
// the light weight stay intact. Where no honest local engine
// exists for humble hardware (image/video generation), the class
// stays API-optional and Chase says so.

import "fmt"

// LocalAux is one downloadable local model for an auxiliary class.
type LocalAux struct {
	Class     string // embeddings | rerank | transcription | speech | decision | text
	Engine    string // external engine that serves it
	MinRAMGB  float64
	NoteES    string
	Model     Model
	Available bool // false = declared not ready, never faked
}

var LocalAuxCatalog = []LocalAux{
	{
		Class: "embeddings", Engine: "llama.cpp (llama-server --embedding)",
		MinRAMGB: 1, Available: true,
		NoteES: "memoria por significado en tu equipo, sin API; índice versionado por modelo y dimensión",
		Model: Model{
			ID: "nomic-embed-text-v1.5-q4km", Name: "Nomic Embed Text v1.5 Q4_K_M",
			File:      "nomic-embed-text-v1.5.Q4_K_M.gguf",
			URL:       "https://huggingface.co/nomic-ai/nomic-embed-text-v1.5-GGUF/resolve/main/nomic-embed-text-v1.5.Q4_K_M.gguf",
			SizeBytes: 84106624, SHA256: "d4e388894e09cf3816e8b0896d81d265b55e7a9fff9ab03fe8bf4ef5e11295ac",
			License: "Apache-2.0", Verified: "2026-12-24",
		},
	},
	{
		Class: "transcription", Engine: "whisper.cpp",
		MinRAMGB: 1, Available: true,
		NoteES: "entender notas de voz en tu equipo, sin subir el audio; ideal para audios sensibles o mala conexión",
		Model: Model{
			ID: "whisper-small-q5_1", Name: "Whisper small q5_1 (whisper.cpp)",
			File:      "ggml-small-q5_1.bin",
			URL:       "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small-q5_1.bin",
			SizeBytes: 190085487, SHA256: "ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb",
			License: "MIT", Verified: "2026-12-24",
		},
	},
	{
		Class: "rerank", Engine: "ONNX Runtime (binario externo)",
		MinRAMGB: 1, Available: true,
		NoteES: "orden fino de búsqueda en tu equipo; BM25 local va primero y el orden es relativo, sin umbral fijo",
		Model: Model{
			ID: "ms-marco-minilm-l6-v2-quint8", Name: "MS MARCO MiniLM L6 v2 (ONNX quint8)",
			File:      "model_quint8_avx2.onnx",
			URL:       "https://huggingface.co/cross-encoder/ms-marco-MiniLM-L-6-v2/resolve/main/onnx/model_quint8_avx2.onnx",
			SizeBytes: 23200716, SHA256: "c80a8b34256ea453093d612e3ac48d3d965a0c0a48c7906709af8b8e28461bf9",
			License: "Apache-2.0", Verified: "2026-12-24",
		},
	},
	{
		Class: "speech", Engine: "Piper (binario externo)",
		MinRAMGB: 1, Available: true,
		NoteES: "voz en español en tu equipo; verifica la licencia de la voz antes de redistribuirla",
		Model: Model{
			ID: "piper-es-davefx-medium", Name: "Piper es_ES davefx medium",
			File:      "es_ES-davefx-medium.onnx",
			URL:       "https://huggingface.co/rhasspy/piper-voices/resolve/main/es/es_ES/davefx/medium/es_ES-davefx-medium.onnx",
			SizeBytes: 63221984, SHA256: "d2c9224e122321aac3c33343957fff4d0f465226cb74c66b0f520ca3f8c0dd07",
			License: "MIT", Verified: "2026-12-24",
		},
	},
	{
		Class: "decision", Engine: "llama.cpp (motor propio de Chase)",
		MinRAMGB: 2, Available: true,
		NoteES: "clasificar y responder sí o no con el modelo local de Chase, solo como herramienta y nunca antes que el modelo principal",
		Model:  Catalog[0],
	},
	{
		Class: "image", Engine: "", MinRAMGB: 0, Available: false,
		NoteES: "generar imagen en un PC humilde no es honesto prometerlo; API opcional con confirmación de costo",
	},
	{
		Class: "video_generation", Engine: "", MinRAMGB: 0, Available: false,
		NoteES: "generar video local exige GPU dedicada; apagado por defecto, API opcional asíncrona",
	},
}

// LocalAuxFor returns the downloadable local option for a class
// and whether this machine can carry it.
func LocalAuxFor(class string, h Hardware) (LocalAux, bool, string) {
	for _, la := range LocalAuxCatalog {
		if la.Class != class {
			continue
		}
		if !la.Available {
			return la, false, la.NoteES
		}
		if h.RAMGB > 0 && h.RAMGB+0.3 < la.MinRAMGB {
			return la, false, fmt.Sprintf("este equipo tiene %.1f GB de RAM y %s pide %.0f GB; mejor API opcional o herramientas locales", h.RAMGB, la.Model.Name, la.MinRAMGB)
		}
		return la, true, la.NoteES
	}
	return LocalAux{}, false, "sin modelo local catalogado para esa clase"
}

// DownloadLocalAux downloads one class model after confirmation.
// The caller owns the confirmation; this never runs by itself.
func DownloadLocalAux(class, dir string, progress func(done, total int64)) (string, error) {
	la, ok, why := LocalAuxFor(class, Detect())
	if !ok {
		return "", fmt.Errorf("%s", why)
	}
	if err := validateCatalogModel(la.Model); err != nil {
		return "", err
	}
	return Download(la.Model, dir, progress)
}
