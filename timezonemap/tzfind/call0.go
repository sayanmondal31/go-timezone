package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call0(lat, lng float64) int {
	if lat < 31.541963 {
		if lng < -105.630949 {
			if lat < 28.333599 {
				if lng < -107.815375 {
					if lat < 26.729418 {
						if tzpolygon.Poly[31].Contains(lat, lng) {
							return 89
						}
						if tzpolygon.Poly[32].Contains(lat, lng) {
							return 116
						} else {
							return 142
						}
					} else if lng < -108.907589 {
						if tzpolygon.Poly[33].Contains(lat, lng) {
							return 89
						}
						if tzpolygon.Poly[34].Contains(lat, lng) {
							return 89
						} else {
							return 116
						}
					} else if lat < 27.531508 {
						if tzpolygon.Poly[35].Contains(lat, lng) {
							return 116
						}
						if tzpolygon.Poly[36].Contains(lat, lng) {
							return 142
						} else {
							return 89
						}
					} else {
						if tzpolygon.Poly[37].Contains(lat, lng) {
							return 116
						}
						if tzpolygon.Poly[38].Contains(lat, lng) {
							return 116
						}
						if tzpolygon.Poly[39].Contains(lat, lng) {
							return 116
						}
						if tzpolygon.Poly[40].Contains(lat, lng) {
							return 116
						} else {
							return 89
						}
					}
				} else if lat < 26.729418 {
					if lng < -106.723162 {
						if tzpolygon.Poly[41].Contains(lat, lng) {
							return 89
						}
						if tzpolygon.Poly[42].Contains(lat, lng) {
							return 149
						} else {
							return 142
						}
					} else {
						if tzpolygon.Poly[43].Contains(lat, lng) {
							return 149
						} else {
							return 89
						}
					}
				} else {
					if tzpolygon.Poly[44].Contains(lat, lng) {
						return 149
					} else {
						return 89
					}
				}
			} else if lng < -107.815375 {
				if lat < 29.937781 {
					if tzpolygon.Poly[45].Contains(lat, lng) {
						return 116
					} else {
						return 89
					}
				} else if lng < -108.907589 {
					if tzpolygon.Poly[46].Contains(lat, lng) {
						return 97
					}
					if tzpolygon.Poly[47].Contains(lat, lng) {
						return 160
					}
					if tzpolygon.Poly[48].Contains(lat, lng) {
						return 164
					} else {
						return 116
					}
				} else if lat < 30.739872 {
					if tzpolygon.Poly[49].Contains(lat, lng) {
						return 89
					}
					if tzpolygon.Poly[50].Contains(lat, lng) {
						return 116
					} else {
						return 160
					}
				} else {
					if tzpolygon.Poly[51].Contains(lat, lng) {
						return 89
					}
					if tzpolygon.Poly[52].Contains(lat, lng) {
						return 97
					}
					if tzpolygon.Poly[53].Contains(lat, lng) {
						return 116
					} else {
						return 160
					}
				}
			} else if lat < 29.937781 {
				if tzpolygon.Poly[54].Contains(lat, lng) {
					return 160
				} else {
					return 89
				}
			} else if lng < -106.723162 {
				if tzpolygon.Poly[55].Contains(lat, lng) {
					return 160
				} else {
					return 89
				}
			} else {
				if tzpolygon.Poly[56].Contains(lat, lng) {
					return 89
				}
				if tzpolygon.Poly[57].Contains(lat, lng) {
					return 97
				} else {
					return 160
				}
			}
		} else if lat < 28.333599 {
			if lng < -103.446522 {
				if lat < 26.729418 {
					if tzpolygon.Poly[58].Contains(lat, lng) {
						return 89
					}
					if tzpolygon.Poly[59].Contains(lat, lng) {
						return 89
					} else {
						return 149
					}
				} else if lng < -104.538735 {
					return 89
				} else if lat < 27.531508 {
					if tzpolygon.Poly[60].Contains(lat, lng) {
						return 89
					}
					if tzpolygon.Poly[61].Contains(lat, lng) {
						return 141
					}
					if tzpolygon.Poly[62].Contains(lat, lng) {
						return 141
					} else {
						return 149
					}
				} else {
					if tzpolygon.Poly[63].Contains(lat, lng) {
						return 89
					}
					if tzpolygon.Poly[64].Contains(lat, lng) {
						return 141
					}
					if tzpolygon.Poly[65].Contains(lat, lng) {
						return 141
					} else {
						return 149
					}
				}
			} else if lat < 26.729418 {
				return 149
			} else if lng < -102.354308 {
				if tzpolygon.Poly[66].Contains(lat, lng) {
					return 141
				} else {
					return 149
				}
			} else {
				if tzpolygon.Poly[67].Contains(lat, lng) {
					return 141
				}
				if tzpolygon.Poly[68].Contains(lat, lng) {
					return 141
				} else {
					return 149
				}
			}
		} else if lng < -103.446522 {
			if lat < 29.937781 {
				if lng < -104.538735 {
					if tzpolygon.Poly[69].Contains(lat, lng) {
						return 88
					}
					if tzpolygon.Poly[70].Contains(lat, lng) {
						return 89
					} else {
						return 160
					}
				} else if lat < 29.135690 {
					if lng < -103.992628 {
						if tzpolygon.Poly[71].Contains(lat, lng) {
							return 160
						} else {
							return 89
						}
					} else {
						if tzpolygon.Poly[72].Contains(lat, lng) {
							return 88
						}
						if tzpolygon.Poly[73].Contains(lat, lng) {
							return 89
						}
						if tzpolygon.Poly[74].Contains(lat, lng) {
							return 141
						}
						if tzpolygon.Poly[75].Contains(lat, lng) {
							return 141
						}
						if tzpolygon.Poly[76].Contains(lat, lng) {
							return 149
						} else {
							return 160
						}
					}
				} else {
					if tzpolygon.Poly[77].Contains(lat, lng) {
						return 160
					} else {
						return 88
					}
				}
			} else {
				if tzpolygon.Poly[78].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[79].Contains(lat, lng) {
					return 89
				}
				if tzpolygon.Poly[80].Contains(lat, lng) {
					return 89
				}
				if tzpolygon.Poly[81].Contains(lat, lng) {
					return 97
				} else {
					return 160
				}
			}
		} else if lat < 29.937781 {
			if lng < -102.354308 {
				if lat < 29.135690 {
					if tzpolygon.Poly[82].Contains(lat, lng) {
						return 88
					}
					if tzpolygon.Poly[83].Contains(lat, lng) {
						return 149
					}
					if tzpolygon.Poly[84].Contains(lat, lng) {
						return 149
					}
					if tzpolygon.Poly[85].Contains(lat, lng) {
						return 160
					} else {
						return 141
					}
				} else {
					if tzpolygon.Poly[86].Contains(lat, lng) {
						return 141
					} else {
						return 88
					}
				}
			} else {
				if tzpolygon.Poly[87].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[88].Contains(lat, lng) {
					return 149
				} else {
					return 141
				}
			}
		} else {
			return 88
		}
	} else {
		if tzpolygon.Poly[89].Contains(lat, lng) {
			return 88
		}
		if tzpolygon.Poly[90].Contains(lat, lng) {
			return 160
		}
		if tzpolygon.Poly[91].Contains(lat, lng) {
			return 164
		} else {
			return 97
		}
	}
}
