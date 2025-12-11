package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call17(lat, lng float64) int {
	if lat < 5.002966 {
		if lng < 31.305676 {
			if lat < 2.156907 {
				if lat < -1.496091 {
					if lng < 29.379876 {
						if lat < -3.322590 {
							if tzpolygon.Poly[1144].Contains(lat, lng) {
								return 12
							}
							if tzpolygon.Poly[1145].Contains(lat, lng) {
								return 18
							} else {
								return 35
							}
						} else if lng < 28.416976 {
							return 35
						} else if lat < -2.409340 {
							if tzpolygon.Poly[1146].Contains(lat, lng) {
								return 29
							}
							if tzpolygon.Poly[1147].Contains(lat, lng) {
								return 35
							} else {
								return 12
							}
						} else {
							if tzpolygon.Poly[1148].Contains(lat, lng) {
								return 29
							} else {
								return 35
							}
						}
					} else if lat < -3.322590 {
						if tzpolygon.Poly[1149].Contains(lat, lng) {
							return 12
						}
						if tzpolygon.Poly[1150].Contains(lat, lng) {
							return 35
						}
						if tzpolygon.Poly[1151].Contains(lat, lng) {
							return 35
						} else {
							return 18
						}
					} else if lng < 30.342776 {
						if tzpolygon.Poly[1152].Contains(lat, lng) {
							return 12
						}
						if tzpolygon.Poly[1153].Contains(lat, lng) {
							return 35
						} else {
							return 29
						}
					} else if lat < -2.409340 {
						if tzpolygon.Poly[1154].Contains(lat, lng) {
							return 12
						}
						if tzpolygon.Poly[1155].Contains(lat, lng) {
							return 29
						}
						if tzpolygon.Poly[1156].Contains(lat, lng) {
							return 29
						} else {
							return 18
						}
					} else {
						if tzpolygon.Poly[1157].Contains(lat, lng) {
							return 12
						}
						if tzpolygon.Poly[1158].Contains(lat, lng) {
							return 18
						}
						if tzpolygon.Poly[1159].Contains(lat, lng) {
							return 18
						} else {
							return 29
						}
					}
				} else if lng < 29.379876 {
					return 35
				} else if lat < 0.330408 {
					if lng < 30.342776 {
						if tzpolygon.Poly[1160].Contains(lat, lng) {
							return 29
						}
						if tzpolygon.Poly[1161].Contains(lat, lng) {
							return 35
						} else {
							return 27
						}
					} else {
						if tzpolygon.Poly[1162].Contains(lat, lng) {
							return 27
						}
						if tzpolygon.Poly[1163].Contains(lat, lng) {
							return 29
						} else {
							return 18
						}
					}
				} else {
					if tzpolygon.Poly[1164].Contains(lat, lng) {
						return 27
					} else {
						return 35
					}
				}
			} else if lng < 29.379876 {
				if tzpolygon.Poly[1165].Contains(lat, lng) {
					return 35
				} else {
					return 26
				}
			} else if lat < 3.579937 {
				if tzpolygon.Poly[1166].Contains(lat, lng) {
					return 26
				}
				if tzpolygon.Poly[1167].Contains(lat, lng) {
					return 27
				} else {
					return 35
				}
			} else if lng < 30.342776 {
				if tzpolygon.Poly[1168].Contains(lat, lng) {
					return 35
				} else {
					return 26
				}
			} else {
				if tzpolygon.Poly[1169].Contains(lat, lng) {
					return 27
				}
				if tzpolygon.Poly[1170].Contains(lat, lng) {
					return 35
				} else {
					return 26
				}
			}
		} else if lat < -0.998942 {
			if tzpolygon.Poly[1171].Contains(lat, lng) {
				return 27
			}
			if tzpolygon.Poly[1172].Contains(lat, lng) {
				return 27
			}
			if tzpolygon.Poly[1173].Contains(lat, lng) {
				return 43
			} else {
				return 18
			}
		} else if lng < 35.766628 {
			if lat < 2.002012 {
				if tzpolygon.Poly[1174].Contains(lat, lng) {
					return 43
				} else {
					return 27
				}
			} else if lng < 33.536152 {
				if tzpolygon.Poly[1175].Contains(lat, lng) {
					return 27
				} else {
					return 26
				}
			} else {
				if tzpolygon.Poly[1176].Contains(lat, lng) {
					return 26
				}
				if tzpolygon.Poly[1177].Contains(lat, lng) {
					return 27
				} else {
					return 43
				}
			}
		} else {
			if tzpolygon.Poly[1178].Contains(lat, lng) {
				return 3
			}
			if tzpolygon.Poly[1179].Contains(lat, lng) {
				return 26
			} else {
				return 43
			}
		}
	} else if lat < 18.070992 {
		if lat < 11.536979 {
			if lng < 33.840828 {
				if lat < 8.269973 {
					if tzpolygon.Poly[1180].Contains(lat, lng) {
						return 26
					} else {
						return 3
					}
				} else if lng < 30.647452 {
					if tzpolygon.Poly[1181].Contains(lat, lng) {
						return 26
					} else {
						return 28
					}
				} else {
					if tzpolygon.Poly[1182].Contains(lat, lng) {
						return 3
					}
					if tzpolygon.Poly[1183].Contains(lat, lng) {
						return 28
					}
					if tzpolygon.Poly[1184].Contains(lat, lng) {
						return 28
					} else {
						return 26
					}
				}
			} else if lat < 8.269973 {
				if lng < 37.034204 {
					if lat < 6.636469 {
						if tzpolygon.Poly[1185].Contains(lat, lng) {
							return 26
						} else {
							return 3
						}
					} else {
						if tzpolygon.Poly[1186].Contains(lat, lng) {
							return 26
						} else {
							return 3
						}
					}
				} else {
					return 3
				}
			} else if lng < 37.034204 {
				if lat < 9.903476 {
					if tzpolygon.Poly[1187].Contains(lat, lng) {
						return 26
					}
					if tzpolygon.Poly[1188].Contains(lat, lng) {
						return 28
					} else {
						return 3
					}
				} else {
					if tzpolygon.Poly[1189].Contains(lat, lng) {
						return 3
					}
					if tzpolygon.Poly[1190].Contains(lat, lng) {
						return 26
					} else {
						return 28
					}
				}
			} else {
				return 3
			}
		} else if lng < 33.840828 {
			if tzpolygon.Poly[1191].Contains(lat, lng) {
				return 26
			} else {
				return 28
			}
		} else if lat < 14.803986 {
			if lng < 37.034204 {
				if tzpolygon.Poly[1192].Contains(lat, lng) {
					return 5
				}
				if tzpolygon.Poly[1193].Contains(lat, lng) {
					return 28
				} else {
					return 3
				}
			} else if lat < 13.170482 {
				return 3
			} else if lng < 38.630892 {
				if tzpolygon.Poly[1194].Contains(lat, lng) {
					return 5
				}
				if tzpolygon.Poly[1195].Contains(lat, lng) {
					return 5
				} else {
					return 3
				}
			} else {
				if tzpolygon.Poly[1196].Contains(lat, lng) {
					return 5
				} else {
					return 3
				}
			}
		} else if lng < 37.034204 {
			if tzpolygon.Poly[1197].Contains(lat, lng) {
				return 5
			} else {
				return 28
			}
		} else {
			if tzpolygon.Poly[1198].Contains(lat, lng) {
				return 3
			}
			if tzpolygon.Poly[1199].Contains(lat, lng) {
				return 28
			} else {
				return 5
			}
		}
	} else if lng < 33.840828 {
		if tzpolygon.Poly[1200].Contains(lat, lng) {
			return 28
		} else {
			return 13
		}
	} else if lat < 22.752268 {
		if tzpolygon.Poly[1201].Contains(lat, lng) {
			return 13
		}
		if tzpolygon.Poly[1202].Contains(lat, lng) {
			return 272
		} else {
			return 28
		}
	} else {
		if tzpolygon.Poly[1203].Contains(lat, lng) {
			return 272
		} else {
			return 13
		}
	}
}
