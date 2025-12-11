package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call19(lat, lng float64) int {
	if lat < -5.149089 {
		if lat < -36.862000 {
			if lat < -58.803000 {
				if lat < -65.969656 {
					if lng < -5.500000 {
						if lat < -86.000000 {
							return 205
						} else {
							if tzpolygon.Poly[1256].Contains(lat, lng) {
								return 317
							} else {
								return 207
							}
						}
					} else if lat < -86.000000 {
						return 205
					} else if lng < 0.000000 {
						return 25
					} else {
						if tzpolygon.Poly[1257].Contains(lat, lng) {
							return 209
						} else {
							return 208
						}
					}
				} else {
					return 302
				}
			} else if lng < -25.846830 {
				return 302
			} else if lng < -9.611753 {
				return 303
			} else {
				return 25
			}
		} else if lng < -5.423415 {
			if lng < -34.599531 {
				return 104
			} else {
				return 303
			}
		} else {
			return call13(lat, lng)
		}
	} else if lng < 7.670478 {
		if lng < -7.367323 {
			if lat < 10.462040 {
				if lng < -15.238664 {
					if lat < 3.393091 {
						return 16
					} else {
						return 156
					}
				} else if lat < 9.999973 {
					if lng < -10.881472 {
						if lat < 8.056728 {
							if tzpolygon.Poly[1258].Contains(lat, lng) {
								return 42
							} else {
								return 22
							}
						} else if lng < -12.638547 {
							if tzpolygon.Poly[1259].Contains(lat, lng) {
								return 22
							} else {
								return 16
							}
						} else {
							if tzpolygon.Poly[1260].Contains(lat, lng) {
								return 22
							} else {
								return 16
							}
						}
					} else if lat < 7.077782 {
						if lng < -9.124398 {
							return 42
						} else if lat < 5.616687 {
							if tzpolygon.Poly[1261].Contains(lat, lng) {
								return 1
							} else {
								return 42
							}
						} else if lng < -8.245860 {
							if tzpolygon.Poly[1262].Contains(lat, lng) {
								return 1
							} else {
								return 42
							}
						} else {
							if tzpolygon.Poly[1263].Contains(lat, lng) {
								return 42
							} else {
								return 1
							}
						}
					} else if lng < -9.124398 {
						if lat < 8.538878 {
							if lng < -10.002935 {
								if tzpolygon.Poly[1264].Contains(lat, lng) {
									return 16
								}
								if tzpolygon.Poly[1265].Contains(lat, lng) {
									return 42
								} else {
									return 22
								}
							} else {
								if tzpolygon.Poly[1266].Contains(lat, lng) {
									return 42
								} else {
									return 16
								}
							}
						} else {
							if tzpolygon.Poly[1267].Contains(lat, lng) {
								return 22
							}
							if tzpolygon.Poly[1268].Contains(lat, lng) {
								return 42
							} else {
								return 16
							}
						}
					} else if lat < 8.538878 {
						if lng < -8.245860 {
							if tzpolygon.Poly[1269].Contains(lat, lng) {
								return 1
							}
							if tzpolygon.Poly[1270].Contains(lat, lng) {
								return 16
							} else {
								return 42
							}
						} else {
							if tzpolygon.Poly[1271].Contains(lat, lng) {
								return 16
							} else {
								return 1
							}
						}
					} else {
						if tzpolygon.Poly[1272].Contains(lat, lng) {
							return 16
						} else {
							return 1
						}
					}
				} else {
					if tzpolygon.Poly[1273].Contains(lat, lng) {
						return 1
					}
					if tzpolygon.Poly[1274].Contains(lat, lng) {
						return 16
					} else {
						return 6
					}
				}
			} else if lat < 17.407117 {
				if lng < -22.454775 {
					return 298
				} else if lat < 12.686238 {
					if lng < -12.180100 {
						if lng < -14.586488 {
							if tzpolygon.Poly[1275].Contains(lat, lng) {
								return 16
							}
							if tzpolygon.Poly[1276].Contains(lat, lng) {
								return 17
							}
							if tzpolygon.Poly[1277].Contains(lat, lng) {
								return 17
							} else {
								return 9
							}
						} else if lng < -13.383294 {
							if tzpolygon.Poly[1278].Contains(lat, lng) {
								return 9
							}
							if tzpolygon.Poly[1279].Contains(lat, lng) {
								return 17
							} else {
								return 16
							}
						} else {
							if tzpolygon.Poly[1280].Contains(lat, lng) {
								return 17
							} else {
								return 16
							}
						}
					} else if lng < -9.773711 {
						if lng < -10.976906 {
							if lat < 11.574139 {
								return 16
							} else if lng < -11.578503 {
								if tzpolygon.Poly[1281].Contains(lat, lng) {
									return 17
								} else {
									return 16
								}
							} else {
								if tzpolygon.Poly[1282].Contains(lat, lng) {
									return 16
								}
								if tzpolygon.Poly[1283].Contains(lat, lng) {
									return 17
								} else {
									return 6
								}
							}
						} else {
							if tzpolygon.Poly[1284].Contains(lat, lng) {
								return 16
							} else {
								return 6
							}
						}
					} else if lng < -8.570517 {
						if tzpolygon.Poly[1285].Contains(lat, lng) {
							return 16
						} else {
							return 6
						}
					} else {
						if tzpolygon.Poly[1286].Contains(lat, lng) {
							return 16
						}
						if tzpolygon.Poly[1287].Contains(lat, lng) {
							return 16
						} else {
							return 6
						}
					}
				} else if lng < -12.576783 {
					if lng < -15.181512 {
						if lat < 15.046677 {
							if tzpolygon.Poly[1288].Contains(lat, lng) {
								return 8
							} else {
								return 17
							}
						} else {
							if tzpolygon.Poly[1289].Contains(lat, lng) {
								return 46
							} else {
								return 17
							}
						}
					} else if lat < 15.046677 {
						if tzpolygon.Poly[1290].Contains(lat, lng) {
							return 8
						}
						if tzpolygon.Poly[1291].Contains(lat, lng) {
							return 46
						} else {
							return 17
						}
					} else if lng < -13.879147 {
						if tzpolygon.Poly[1292].Contains(lat, lng) {
							return 46
						} else {
							return 17
						}
					} else {
						if tzpolygon.Poly[1293].Contains(lat, lng) {
							return 46
						} else {
							return 17
						}
					}
				} else if lng < -9.972053 {
					if lat < 15.046677 {
						if lng < -11.274418 {
							if lat < 13.866458 {
								if tzpolygon.Poly[1294].Contains(lat, lng) {
									return 17
								} else {
									return 6
								}
							} else if lng < -11.925600 {
								if tzpolygon.Poly[1295].Contains(lat, lng) {
									return 6
								}
								if tzpolygon.Poly[1296].Contains(lat, lng) {
									return 46
								} else {
									return 17
								}
							} else {
								if tzpolygon.Poly[1297].Contains(lat, lng) {
									return 46
								} else {
									return 6
								}
							}
						} else {
							return 6
						}
					} else {
						if tzpolygon.Poly[1298].Contains(lat, lng) {
							return 6
						} else {
							return 46
						}
					}
				} else {
					if tzpolygon.Poly[1299].Contains(lat, lng) {
						return 46
					} else {
						return 6
					}
				}
			} else {
				if tzpolygon.Poly[1300].Contains(lat, lng) {
					return 4
				}
				if tzpolygon.Poly[1301].Contains(lat, lng) {
					return 46
				} else {
					return 21
				}
			}
		} else if lat < 1.925760 {
			if lat < -0.707757 {
				return 37
			} else {
				return 49
			}
		} else {
			return call14(lat, lng)
		}
	} else if lng < 27.454076 {
		if lat < 5.392003 {
			return call15(lat, lng)
		} else {
			return call16(lat, lng)
		}
	} else {
		return call17(lat, lng)
	}
}
