package ui

// ShihTzuFace es la carita de Chase en código (ASCII), pedida por
// Lucas al iniciar: el perrito Shih Tzu de la casa, con su moño,
// las orejas largas de pelo a los lados y la barba. Se imprime al
// abrir el chat en terminal y el desktop; 0 tokens, sin imágenes.
const ShihTzuFace = `        .-~~~~-.
     .~  .-""-.  ~.
    ((  /  o  o  \  ))
    (( |    __    | ))
     (( \  (__)  / ))
      '~._/\/\/\_.~'`

// Banner es la carita con el saludo de arranque de Chase.
func Banner(subtitle string) string {
	s := ShihTzuFace + "\n🐶 Chase"
	if subtitle != "" {
		s += " — " + subtitle
	}
	return s
}
