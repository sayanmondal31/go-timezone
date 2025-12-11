package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call18(lat, lng float64) int {
	if lat < -13.692378 {
		if lat < -28.393264 {
			if lat < -45.999874 {
				if lat < -56.248000 {
					if lat < -61.600000 {
						if lat < -66.000000 {
							if lat < -86.000000 {
								return 205
							} else if lng < -67.500000 {
								return 207
							} else {
								if tzpolygon.Poly[1204].Contains(lat, lng) {
									return 207
								} else {
									return 70
								}
							}
						} else if lat < -64.000000 {
							if tzpolygon.Poly[1205].Contains(lat, lng) {
								return 206
							} else {
								return 70
							}
						} else {
							if tzpolygon.Poly[1206].Contains(lat, lng) {
								return 169
							} else {
								return 70
							}
						}
					} else if lat < -58.362500 {
						return 70
					} else {
						return 169
					}
				} else if lng < -63.453630 {
					if lng < -69.122039 {
						if lat < -50.972131 {
							if tzpolygon.Poly[1207].Contains(lat, lng) {
								return 65
							} else {
								return 169
							}
						} else if lng < -71.956244 {
							if lat < -48.486002 {
								if lng < -73.373347 {
									if tzpolygon.Poly[1208].Contains(lat, lng) {
										return 65
									}
									if tzpolygon.Poly[1209].Contains(lat, lng) {
										return 65
									}
									if tzpolygon.Poly[1210].Contains(lat, lng) {
										return 177
									} else {
										return 169
									}
								} else if lat < -49.729067 {
									if tzpolygon.Poly[1211].Contains(lat, lng) {
										return 65
									} else {
										return 169
									}
								} else {
									if tzpolygon.Poly[1212].Contains(lat, lng) {
										return 169
									}
									if tzpolygon.Poly[1213].Contains(lat, lng) {
										return 177
									}
									if tzpolygon.Poly[1214].Contains(lat, lng) {
										return 177
									} else {
										return 65
									}
								}
							} else {
								if tzpolygon.Poly[1215].Contains(lat, lng) {
									return 65
								}
								if tzpolygon.Poly[1216].Contains(lat, lng) {
									return 65
								}
								if tzpolygon.Poly[1217].Contains(lat, lng) {
									return 65
								}
								if tzpolygon.Poly[1218].Contains(lat, lng) {
									return 65
								} else {
									return 177
								}
							}
						} else {
							if tzpolygon.Poly[1219].Contains(lat, lng) {
								return 60
							}
							if tzpolygon.Poly[1220].Contains(lat, lng) {
								return 177
							}
							if tzpolygon.Poly[1221].Contains(lat, lng) {
								return 177
							}
							if tzpolygon.Poly[1222].Contains(lat, lng) {
								return 177
							} else {
								return 65
							}
						}
					} else if lat < -51.089499 {
						if tzpolygon.Poly[1223].Contains(lat, lng) {
							return 65
						}
						if tzpolygon.Poly[1224].Contains(lat, lng) {
							return 169
						} else {
							return 70
						}
					} else {
						if tzpolygon.Poly[1225].Contains(lat, lng) {
							return 60
						} else {
							return 65
						}
					}
				} else if lng < -57.366237 {
					return 304
				} else {
					return 302
				}
			} else {
				return call6(lat, lng)
			}
		} else if lng < -58.171500 {
			return call8(lat, lng)
		} else if lat < -27.383750 {
			if lng < -56.929806 {
				if lng < -57.411484 {
					if tzpolygon.Poly[1226].Contains(lat, lng) {
						return 71
					} else {
						return 61
					}
				} else {
					if tzpolygon.Poly[1227].Contains(lat, lng) {
						return 71
					} else {
						return 61
					}
				}
			} else if lng < -56.217655 {
				if tzpolygon.Poly[1228].Contains(lat, lng) {
					return 71
				} else {
					return 61
				}
			} else if lng < -52.173129 {
				if lng < -54.195392 {
					if lng < -55.206523 {
						if tzpolygon.Poly[1229].Contains(lat, lng) {
							return 71
						}
						if tzpolygon.Poly[1230].Contains(lat, lng) {
							return 179
						}
						if tzpolygon.Poly[1231].Contains(lat, lng) {
							return 179
						} else {
							return 61
						}
					} else {
						if tzpolygon.Poly[1232].Contains(lat, lng) {
							return 61
						} else {
							return 179
						}
					}
				} else {
					return 179
				}
			} else {
				return 179
			}
		} else {
			return call7(lat, lng)
		}
	} else if lat < 13.583000 {
		return call12(lat, lng)
	} else if lng < -64.059729 {
		if lng < -70.864359 {
			if lat < 20.888781 {
				if lng < -72.827404 {
					if tzpolygon.Poly[1233].Contains(lat, lng) {
						return 115
					}
					if tzpolygon.Poly[1234].Contains(lat, lng) {
						return 152
					} else {
						return 165
					}
				} else if lat < 19.079476 {
					if tzpolygon.Poly[1235].Contains(lat, lng) {
						return 165
					} else {
						return 178
					}
				} else {
					if tzpolygon.Poly[1236].Contains(lat, lng) {
						return 178
					} else {
						return 165
					}
				}
			} else {
				if tzpolygon.Poly[1237].Contains(lat, lng) {
					return 152
				}
				if tzpolygon.Poly[1238].Contains(lat, lng) {
					return 178
				} else {
					return 108
				}
			}
		} else if lng < -67.633762 {
			if lng < -68.110146 {
				if tzpolygon.Poly[1239].Contains(lat, lng) {
					return 168
				} else {
					return 178
				}
			} else {
				return 168
			}
		} else if lat < 17.995840 {
			if lng < -65.116124 {
				return 168
			} else {
				return 186
			}
		} else if lng < -65.040186 {
			if tzpolygon.Poly[1240].Contains(lat, lng) {
				return 186
			} else {
				return 168
			}
		} else {
			if tzpolygon.Poly[1241].Contains(lat, lng) {
				return 186
			} else {
				return 194
			}
		}
	} else if lng < -62.584402 {
		if lat < 17.615815 {
			if lat < 15.915843 {
				return 85
			} else {
				if tzpolygon.Poly[1242].Contains(lat, lng) {
					return 131
				} else {
					return 184
				}
			}
		} else {
			if tzpolygon.Poly[1243].Contains(lat, lng) {
				return 131
			}
			if tzpolygon.Poly[1244].Contains(lat, lng) {
				return 135
			}
			if tzpolygon.Poly[1245].Contains(lat, lng) {
				return 139
			}
			if tzpolygon.Poly[1246].Contains(lat, lng) {
				return 182
			} else {
				return 55
			}
		}
	} else if lat < 15.787222 {
		if lat < 15.079510 {
			if lat < 14.272500 {
				if lng < -61.003889 {
					if tzpolygon.Poly[1247].Contains(lat, lng) {
						return 140
					} else {
						return 185
					}
				} else {
					if tzpolygon.Poly[1248].Contains(lat, lng) {
						return 140
					} else {
						return 185
					}
				}
			} else {
				if tzpolygon.Poly[1249].Contains(lat, lng) {
					return 99
				} else {
					return 140
				}
			}
		} else if lng < -61.442500 {
			if tzpolygon.Poly[1250].Contains(lat, lng) {
				return 110
			} else {
				return 99
			}
		} else {
			if tzpolygon.Poly[1251].Contains(lat, lng) {
				return 110
			} else {
				return 99
			}
		}
	} else if lng < -62.140067 {
		if tzpolygon.Poly[1252].Contains(lat, lng) {
			return 56
		}
		if tzpolygon.Poly[1253].Contains(lat, lng) {
			return 184
		} else {
			return 151
		}
	} else if lat < 16.714000 {
		if tzpolygon.Poly[1254].Contains(lat, lng) {
			return 151
		} else {
			return 110
		}
	} else {
		if tzpolygon.Poly[1255].Contains(lat, lng) {
			return 151
		} else {
			return 56
		}
	}
}
