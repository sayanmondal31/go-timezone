package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call16(lat, lng float64) int {
	if lng < 15.996667 {
		if lat < 20.353056 {
			if lat < 12.872529 {
				if lng < 11.833573 {
					if lat < 9.132266 {
						if lng < 9.752025 {
							if tzpolygon.Poly[1088].Contains(lat, lng) {
								return 20
							} else {
								return 31
							}
						} else if lat < 7.262135 {
							if lng < 10.792799 {
								if tzpolygon.Poly[1089].Contains(lat, lng) {
									return 31
								} else {
									return 20
								}
							} else {
								if tzpolygon.Poly[1090].Contains(lat, lng) {
									return 20
								} else {
									return 31
								}
							}
						} else {
							return 31
						}
					} else {
						if tzpolygon.Poly[1091].Contains(lat, lng) {
							return 45
						} else {
							return 31
						}
					}
				} else if lat < 9.132266 {
					if lng < 13.915120 {
						if tzpolygon.Poly[1092].Contains(lat, lng) {
							return 31
						} else {
							return 20
						}
					} else if lat < 7.262135 {
						if tzpolygon.Poly[1093].Contains(lat, lng) {
							return 7
						} else {
							return 20
						}
					} else {
						if tzpolygon.Poly[1094].Contains(lat, lng) {
							return 7
						}
						if tzpolygon.Poly[1095].Contains(lat, lng) {
							return 20
						} else {
							return 44
						}
					}
				} else if lng < 13.915120 {
					if tzpolygon.Poly[1096].Contains(lat, lng) {
						return 20
					} else {
						return 31
					}
				} else if lat < 11.002398 {
					if tzpolygon.Poly[1097].Contains(lat, lng) {
						return 44
					} else {
						return 20
					}
				} else if lng < 14.955893 {
					if lat < 11.937464 {
						if tzpolygon.Poly[1098].Contains(lat, lng) {
							return 31
						} else {
							return 20
						}
					} else {
						if tzpolygon.Poly[1099].Contains(lat, lng) {
							return 31
						}
						if tzpolygon.Poly[1100].Contains(lat, lng) {
							return 44
						} else {
							return 20
						}
					}
				} else {
					if tzpolygon.Poly[1101].Contains(lat, lng) {
						return 44
					} else {
						return 20
					}
				}
			} else if lng < 11.833573 {
				if tzpolygon.Poly[1102].Contains(lat, lng) {
					return 45
				} else {
					return 31
				}
			} else if lat < 16.612793 {
				if lng < 13.915120 {
					if lat < 14.742661 {
						if lng < 12.874346 {
							if tzpolygon.Poly[1103].Contains(lat, lng) {
								return 45
							} else {
								return 31
							}
						} else {
							if tzpolygon.Poly[1104].Contains(lat, lng) {
								return 31
							}
							if tzpolygon.Poly[1105].Contains(lat, lng) {
								return 44
							} else {
								return 45
							}
						}
					} else {
						if tzpolygon.Poly[1106].Contains(lat, lng) {
							return 44
						} else {
							return 45
						}
					}
				} else {
					if tzpolygon.Poly[1107].Contains(lat, lng) {
						return 20
					}
					if tzpolygon.Poly[1108].Contains(lat, lng) {
						return 31
					}
					if tzpolygon.Poly[1109].Contains(lat, lng) {
						return 45
					} else {
						return 44
					}
				}
			} else {
				if tzpolygon.Poly[1110].Contains(lat, lng) {
					return 44
				} else {
					return 45
				}
			}
		} else if lng < 11.833573 {
			if tzpolygon.Poly[1111].Contains(lat, lng) {
				return 45
			}
			if tzpolygon.Poly[1112].Contains(lat, lng) {
				return 50
			} else {
				return 4
			}
		} else {
			if tzpolygon.Poly[1113].Contains(lat, lng) {
				return 4
			}
			if tzpolygon.Poly[1114].Contains(lat, lng) {
				return 44
			}
			if tzpolygon.Poly[1115].Contains(lat, lng) {
				return 50
			} else {
				return 45
			}
		}
	} else if lat < 11.001389 {
		if lng < 21.725372 {
			if lng < 18.861019 {
				if lat < 8.196696 {
					if lng < 17.428843 {
						if tzpolygon.Poly[1116].Contains(lat, lng) {
							return 44
						} else {
							return 7
						}
					} else {
						if tzpolygon.Poly[1117].Contains(lat, lng) {
							return 44
						} else {
							return 7
						}
					}
				} else {
					if tzpolygon.Poly[1118].Contains(lat, lng) {
						return 7
					} else {
						return 44
					}
				}
			} else if lat < 8.196696 {
				return 7
			} else if lng < 20.293195 {
				if lat < 9.599042 {
					if lng < 19.577107 {
						if tzpolygon.Poly[1119].Contains(lat, lng) {
							return 44
						} else {
							return 7
						}
					} else {
						if tzpolygon.Poly[1120].Contains(lat, lng) {
							return 44
						} else {
							return 7
						}
					}
				} else {
					return 44
				}
			} else {
				if tzpolygon.Poly[1121].Contains(lat, lng) {
					return 44
				} else {
					return 7
				}
			}
		} else if lng < 24.589724 {
			if lat < 8.196696 {
				return 7
			} else if lng < 23.157548 {
				if tzpolygon.Poly[1122].Contains(lat, lng) {
					return 28
				}
				if tzpolygon.Poly[1123].Contains(lat, lng) {
					return 44
				}
				if tzpolygon.Poly[1124].Contains(lat, lng) {
					return 44
				} else {
					return 7
				}
			} else if lat < 9.599042 {
				if lng < 23.873636 {
					if tzpolygon.Poly[1125].Contains(lat, lng) {
						return 26
					}
					if tzpolygon.Poly[1126].Contains(lat, lng) {
						return 28
					} else {
						return 7
					}
				} else {
					if tzpolygon.Poly[1127].Contains(lat, lng) {
						return 7
					}
					if tzpolygon.Poly[1128].Contains(lat, lng) {
						return 26
					} else {
						return 28
					}
				}
			} else {
				if tzpolygon.Poly[1129].Contains(lat, lng) {
					return 7
				}
				if tzpolygon.Poly[1130].Contains(lat, lng) {
					return 28
				} else {
					return 26
				}
			}
		} else if lat < 8.196696 {
			if lng < 26.021900 {
				if tzpolygon.Poly[1131].Contains(lat, lng) {
					return 26
				} else {
					return 7
				}
			} else {
				if tzpolygon.Poly[1132].Contains(lat, lng) {
					return 7
				} else {
					return 26
				}
			}
		} else if lng < 26.021900 {
			if lat < 9.599042 {
				if tzpolygon.Poly[1133].Contains(lat, lng) {
					return 7
				}
				if tzpolygon.Poly[1134].Contains(lat, lng) {
					return 26
				} else {
					return 28
				}
			} else if lng < 25.305812 {
				if tzpolygon.Poly[1135].Contains(lat, lng) {
					return 28
				} else {
					return 26
				}
			} else {
				if tzpolygon.Poly[1136].Contains(lat, lng) {
					return 28
				} else {
					return 26
				}
			}
		} else {
			if tzpolygon.Poly[1137].Contains(lat, lng) {
				return 28
			} else {
				return 26
			}
		}
	} else if lat < 19.217466 {
		if lng < 21.725372 {
			return 44
		} else if lat < 15.109428 {
			if lng < 24.589724 {
				if lat < 13.055408 {
					if tzpolygon.Poly[1138].Contains(lat, lng) {
						return 28
					} else {
						return 44
					}
				} else {
					if tzpolygon.Poly[1139].Contains(lat, lng) {
						return 44
					} else {
						return 28
					}
				}
			} else {
				return 28
			}
		} else {
			if tzpolygon.Poly[1140].Contains(lat, lng) {
				return 44
			} else {
				return 28
			}
		}
	} else {
		if tzpolygon.Poly[1141].Contains(lat, lng) {
			return 13
		}
		if tzpolygon.Poly[1142].Contains(lat, lng) {
			return 28
		}
		if tzpolygon.Poly[1143].Contains(lat, lng) {
			return 44
		} else {
			return 50
		}
	}
}
