# Tests

| Test | setup → call → expected |
|---|---|
| [TestFile_AcceptsAllowedTypeFromBytes](../tests/file_test.go) | `k := input.File(filetype.Images, 1024)`; `k.ValidateFile(png)` → `filetype.PNG`, no error |
| [TestFile_IgnoresWhatTheClientClaims](../tests/file_test.go) | the SVG bytes with `k := input.File(filetype.NewAllowlist(filetype.PNG), 1024)` → error (the type comes from the bytes) |
| [TestFile_RejectsSVG](../tests/file_test.go) | `k.ValidateFile(svgBytes)` with `filetype.Images` → error whose text contains `SVG` |
| [TestFile_RejectsOverMaxBytes](../tests/file_test.go) | `input.File(filetype.Images, 4).ValidateFile(png)` (10 bytes) → error; `MaxBytes()` is 4 |
| [TestFile_KeyValidation](../tests/file_test.go) | `Validate("01HX9-a_b.png")` → nil; `Validate("../x.png")` → error; `Validate("a/b.png")` → error; `Validate("")` with the kind required → error |
| [TestFile_StorageIsText](../tests/file_test.go) | `k.Storage()` is `model.FieldText`, `k.Name()` is `"file"` |
| [TestFile_CloneKeepsTheRules](../tests/file_test.go) | `c := k.Clone("form", "logo").(input.FileKind)`; `c.MaxBytes()` is the same; `c.ValidateFile(svgBytes)` still errors |
| [TestCanonicalIP](../inputs_test.go) | |
| [TestClone_Preservation](../inputs_test.go) | |
| [TestIP_Placeholder](../inputs_test.go) | |
| [TestMasked_DefaultsFalse](../mask_test.go) | |
| [TestMasked_DoesNotAffectValidation](../mask_test.go) | |
| [TestMasked_SurvivesClone](../mask_test.go) | |
| [TestPassword_IsMaskedByDefault](../mask_test.go) | |
| [TestCanonicalMAC](../tests/mac_test.go) | |
| [TestIsLocallyAdministeredMAC](../tests/mac_test.go) | |
| [TestMACClonedField](../tests/mac_test.go) | |
| [TestMACValidateAccepts](../tests/mac_test.go) | |
| [TestMACValidateEmptyMatchesIP](../tests/mac_test.go) | |
| [TestMACValidateRejects](../tests/mac_test.go) | |
| [TestIPPlaceholderTranslated](../tests/placeholder_translate_test.go) | |
| [TestNormalizeRUT_AnyWayItIsWritten](../tests/rut_normalize_test.go) | |
| [TestFormatRUTSeparatesThousandsInEveryWayOfWritingIt](../tests/rut_normalize_test.go) | |
| [TestFormatNameCapitalisesWordsAndKeepsParticlesLower](../tests/name_format_test.go) | |
| [TestSelectWithOptionsChecksMembership](../tests/select_test.go) | |
| [TestSelectWithoutOptionsAcceptsIDs](../tests/select_test.go) | |
| [Test_Validation](../validation_test.go) | |
| [TestImageFile_AcceptsImageRejectsPDF](../tests/file_kinds_test.go) | `input.ImageFile(1024).ValidateFile(png)` ok; `ValidateFile(pdf)` → error |
| [TestDocumentFile_AcceptsPDFRejectsImage](../tests/file_kinds_test.go) | `input.DocumentFile(1024).ValidateFile(pdf)` ok; `ValidateFile(png)` → error |
| [TestScanFile_AcceptsImageAndPDF](../tests/file_kinds_test.go) | `input.ScanFile(1024)`: `ValidateFile(png)` ok and `ValidateFile(pdf)` ok |
| [TestVideoFile_AcceptsMP4RejectsAudio](../tests/file_kinds_test.go) | `input.VideoFile(1024).ValidateFile(mp4)` ok; `ValidateFile(wav)` → error |
| [TestAudioFile_AcceptsWAVRejectsVideo](../tests/file_kinds_test.go) | `input.AudioFile(1024).ValidateFile(wav)` ok; `ValidateFile(mp4)` → error |
| [TestFileKinds_StoreText](../tests/file_kinds_test.go) | each of the five: `Storage()` is `model.FieldText`, `Name()` is `"file"`, `MaxBytes()` is the number given |
| [TestSearchableText_ShortFreeTextKindsEnter](../tests/searchable_text_test.go) | `Text`, `Phone`, `Email`, `Rut` implement `model.SearchableText` |
| [TestSearchableText_OtherKindsStayOut](../tests/searchable_text_test.go) | `Textarea`, `Address`, `Select`, `Checkbox`, `Gender`, `Password` do not implement it |
| [TestFile_AcceptsAnswersWhichTypesTheFieldTakes](../tests/file_test.go) | `input.ScanFile(1024).Accepts(filetype.JPEG)` → true; `input.DocumentFile(1024).Accepts(filetype.JPEG)` → false |
| [TestFile_KeepsFullQualityStopsThePhotoShrinking](../tests/file_test.go) | `input.ScanFile(1024).ShrinksPhotos()` → true; `input.ScanFile(1024).KeepsFullQuality()`: `ShrinksPhotos()` → false, also on its `Clone`; `Accepts(filetype.PDF)` and `MaxBytes()` unchanged |
| [TestFormatPhoneGroupsTheNationalDigits](../tests/phone_format_test.go) | `input.FormatPhone("+56935442203")` → `"+56 9 3544 2203"`; a number without `+` comes back unchanged |
| [TestFreeTextKindsAcceptSpanishAccents](../tests/spanish_accents_test.go) | `Address().Validate("Avenida Pérez 120, Concepción")` → nil; `Search().Validate("Oftalmología")` → nil |
| [TestSVGKindTakesIconMarkupAndRefusesAttacks](../tests/svg_kind_test.go) | `input.SVG().Validate(icon)` with a `currentColor` path → nil; markup with `script`, `href`, `foreignObject` or `&` → error |
| [TestFreeTextKindsAcceptProse](../tests/prose_signs_test.go) | `Text` and `Textarea` accept what people write: `120/80`, `(+)`, `95%`, short answers; `Textarea` also a pasted tab |
| [TestFreeTextKindsRefuseHTMLSigns](../tests/prose_signs_test.go) | Both refuse `<`, `>`, `&` and quotes |
