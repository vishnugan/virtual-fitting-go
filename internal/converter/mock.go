package converter

import (
	"encoding/json"
)

// GenerateGLTF returns a simple cube GLTF model as JSON
// This is a minimal GLTF 2.0 model with a single cube mesh
func GenerateGLTF() ([]byte, error) {
	// Create a minimal GLTF 2.0 model (cube)
	model := map[string]interface{}{
		"asset": map[string]interface{}{
			"generator": "JPEG to 3D GLTF Converter",
			"version":   "2.0",
		},
		"scene": 0,
		"scenes": []map[string]interface{}{
			{
				"nodes": []int{0},
			},
		},
		"nodes": []map[string]interface{}{
			{
				"mesh": 0,
			},
		},
		"meshes": []map[string]interface{}{
			{
				"primitives": []map[string]interface{}{
					{
						"attributes": map[string]interface{}{
							"POSITION": 0,
						},
						"indices": 1,
						"material": 0,
					},
				},
			},
		},
		"accessors": []map[string]interface{}{
			{
				"bufferView": 0,
				"componentType": 5126,
				"count":        8,
				"type":         "VEC3",
				"max":          []float32{1.0, 1.0, 1.0},
				"min":          []float32{-1.0, -1.0, -1.0},
			},
			{
				"bufferView": 1,
				"componentType": 5125,
				"count":        36,
				"type":         "SCALAR",
			},
		},
		"bufferViews": []map[string]interface{}{
			{
				"buffer":     0,
				"byteOffset": 0,
				"byteStride": 12,
			},
			{
				"buffer":     0,
				"byteOffset": 96,
			},
		},
		"buffers": []map[string]interface{}{
			{
				"byteLength": 240,
				"uri":        "data:application/octet-stream;base64,AACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AAAAAAAAAAAAAAAAQAAAABAAAABFAAAAAkAAAAUAAABZAAAAHgAAAHMAAAB4AAAA/QAAAH8AAACB",
			},
		},
		"materials": []map[string]interface{}{
			{
				"pbrMetallicRoughness": map[string]interface{}{
					"baseColorFactor": []float32{0.8, 0.8, 0.8, 1.0},
					"metallicFactor":  0.0,
					"roughnessFactor": 0.5,
				},
			},
		},
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(model, "", "  ")
	if err != nil {
		return nil, err
	}

	return data, nil
}
