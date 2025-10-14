package utils

// OPTIONS

var FilePath string = "./assets/"
var StartKey string = "##start"
var EndKey string = "##end"
var PrefixCommentsKey string = "#"
var SeparatorLinkKey string = "-"
var SeparatorRoomKey string = " "
var MinQuantityAntToStart int = 1
var LaunchProgram string = "go run <path> data.txt"
var VisualizerBonusLaunchKey string = "BONUS: add \"visualizer\" for 3d visual"

// COLORS

var Black string = "\033[30m"
var Red string = "\033[31m"
var Green string = "\033[32m"
var Yellow string = "\033[33m"
var Blue string = "\033[34m"
var Magenta string = "\033[35m"
var Cyan string = "\033[36m"
var White string = "\033[37m"
var Bold string = "\033[1m"
var Reset string = "\033[0m"

// ERRORS

var ErrorPrefixMessage = string(Red + Bold + "[ERROR] " + Reset)

var ErrorNumberStartKey = string(ErrorPrefixMessage + Red + "%d start key found " + Yellow + "(number required is 1)\n" + Reset)
var ErrorNumberEndKey = string(ErrorPrefixMessage + Red + "%d end key found " + Yellow + "(number required is 1)\n" + Reset)

var ErrorNumberAnt = string(ErrorPrefixMessage + Red + "Not enough ants !\n" + Reset)
var ErrorNotUniqueRoomName = string(ErrorPrefixMessage + Red + "Name of two rooms is same : %s\n" + Reset)
var ErrorNotUniqueRoomCoords = string(ErrorPrefixMessage + Red + "Coords of two rooms is same : %s\n" + Reset)
var ErrorNotLinkForThisRoom = string(ErrorPrefixMessage + Red + "Room %s haven't link specified !\n" + Reset)

var ErrorCoordsFormat = string(ErrorPrefixMessage + Red + "Room %s haven't good coords format " + Yellow + "(format is : ID x y)\n" + Reset)
var ErrorNotCorrectNumberArgLinks = string(ErrorPrefixMessage + Red + "Bad correct format for links" + Yellow + "(format is : ID-ID)\n" + Reset)

var ErrorVarConvert = string(ErrorPrefixMessage + Red + "Error to convert %s " + Yellow + "(error : %s)\n" + Reset)
var ErrorReadFile = string(ErrorPrefixMessage + Red + "Error to read %s file " + Yellow + "(error : %s)\n" + Reset)
var ErrorNotCorrectNumberArgInput = string(ErrorPrefixMessage + Red + "Not valid number of args " + Yellow + "(format is : " + LaunchProgram + ") " + Magenta + "(" + VisualizerBonusLaunchKey + ")\n" + Reset)

// OUTPUT

var CurrentTurn = string(Cyan + "Turn " + Bold + "%d" + Reset + ":\n" + Reset)
var AntMove = string(Green + "Ant" + Bold + " %d" + Reset + " -> " + Magenta + "Room" + Bold + " %s\n" + Reset)
var FinalAntMove = string(Green + "Ant" + Bold + " %d" + Reset + " -> " + Red + "finished on room" + Bold + " %s\n" + Reset)
var SeparatorOutputValues = string("----------\n")
