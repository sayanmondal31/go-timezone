package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call15(lat, lng float64) int {
	if lng < 18.643611 {
		if lat < 3.989000 {
			if lat < -4.388063 {
				if lng < 14.197547 {
					if lng < 12.745379 {
						if tzpolygon.Poly[1021].Contains(lat, lng) {
							return 11
						}
						if tzpolygon.Poly[1022].Contains(lat, lng) {
							return 30
						} else {
							return 34
						}
					} else if lng < 13.471463 {
						if tzpolygon.Poly[1023].Contains(lat, lng) {
							return 30
						}
						if tzpolygon.Poly[1024].Contains(lat, lng) {
							return 34
						} else {
							return 11
						}
					} else {
						if tzpolygon.Poly[1025].Contains(lat, lng) {
							return 11
						} else {
							return 30
						}
					}
				} else {
					if tzpolygon.Poly[1026].Contains(lat, lng) {
						return 11
					} else {
						return 30
					}
				}
			} else if lng < 14.539444 {
				if lat < -0.589167 {
					if lat < -4.278450 {
						if tzpolygon.Poly[1027].Contains(lat, lng) {
							return 30
						} else {
							return 11
						}
					} else if lng < 11.519834 {
						if tzpolygon.Poly[1028].Contains(lat, lng) {
							return 11
						} else {
							return 32
						}
					} else if lat < -2.433809 {
						if tzpolygon.Poly[1029].Contains(lat, lng) {
							return 32
						}
						if tzpolygon.Poly[1030].Contains(lat, lng) {
							return 32
						}
						if tzpolygon.Poly[1031].Contains(lat, lng) {
							return 32
						}
						if tzpolygon.Poly[1032].Contains(lat, lng) {
							return 32
						} else {
							return 11
						}
					} else if lng < 13.029639 {
						if tzpolygon.Poly[1033].Contains(lat, lng) {
							return 11
						}
						if tzpolygon.Poly[1034].Contains(lat, lng) {
							return 11
						} else {
							return 32
						}
					} else if lat < -1.511488 {
						if tzpolygon.Poly[1035].Contains(lat, lng) {
							return 32
						} else {
							return 11
						}
					} else {
						if tzpolygon.Poly[1036].Contains(lat, lng) {
							return 11
						} else {
							return 32
						}
					}
				} else if lat < 2.449845 {
					if lng < 11.529307 {
						if tzpolygon.Poly[1037].Contains(lat, lng) {
							return 20
						}
						if tzpolygon.Poly[1038].Contains(lat, lng) {
							return 32
						} else {
							return 37
						}
					} else if lat < 0.930339 {
						if tzpolygon.Poly[1039].Contains(lat, lng) {
							return 32
						} else {
							return 11
						}
					} else if lng < 13.034375 {
						if tzpolygon.Poly[1040].Contains(lat, lng) {
							return 32
						} else {
							return 20
						}
					} else if lat < 1.690092 {
						if tzpolygon.Poly[1041].Contains(lat, lng) {
							return 11
						} else {
							return 32
						}
					} else {
						if tzpolygon.Poly[1042].Contains(lat, lng) {
							return 11
						}
						if tzpolygon.Poly[1043].Contains(lat, lng) {
							return 20
						} else {
							return 32
						}
					}
				} else {
					if tzpolygon.Poly[1044].Contains(lat, lng) {
						return 20
					} else {
						return 37
					}
				}
			} else if lat < -0.199531 {
				if tzpolygon.Poly[1045].Contains(lat, lng) {
					return 30
				} else {
					return 11
				}
			} else if lat < 1.894734 {
				if tzpolygon.Poly[1046].Contains(lat, lng) {
					return 20
				}
				if tzpolygon.Poly[1047].Contains(lat, lng) {
					return 30
				} else {
					return 11
				}
			} else if lng < 16.591527 {
				if lat < 2.941867 {
					if lng < 15.565486 {
						if tzpolygon.Poly[1048].Contains(lat, lng) {
							return 20
						} else {
							return 11
						}
					} else {
						if tzpolygon.Poly[1049].Contains(lat, lng) {
							return 7
						}
						if tzpolygon.Poly[1050].Contains(lat, lng) {
							return 11
						}
						if tzpolygon.Poly[1051].Contains(lat, lng) {
							return 11
						} else {
							return 20
						}
					}
				} else {
					if tzpolygon.Poly[1052].Contains(lat, lng) {
						return 11
					}
					if tzpolygon.Poly[1053].Contains(lat, lng) {
						return 20
					} else {
						return 7
					}
				}
			} else if lat < 2.941867 {
				if tzpolygon.Poly[1054].Contains(lat, lng) {
					return 30
				} else {
					return 11
				}
			} else {
				if tzpolygon.Poly[1055].Contains(lat, lng) {
					return 7
				}
				if tzpolygon.Poly[1056].Contains(lat, lng) {
					return 30
				} else {
					return 11
				}
			}
		} else if lng < 8.831418 {
			if tzpolygon.Poly[1057].Contains(lat, lng) {
				return 31
			} else {
				return 20
			}
		} else if lng < 15.179509 {
			if lat < 4.056659 {
				if tzpolygon.Poly[1058].Contains(lat, lng) {
					return 7
				} else {
					return 20
				}
			} else {
				if tzpolygon.Poly[1059].Contains(lat, lng) {
					return 7
				} else {
					return 20
				}
			}
		} else {
			if tzpolygon.Poly[1060].Contains(lat, lng) {
				return 30
			} else {
				return 7
			}
		}
	} else if lat < 0.121457 {
		if lng < 23.048844 {
			if lat < -2.513816 {
				if tzpolygon.Poly[1061].Contains(lat, lng) {
					return 35
				} else {
					return 30
				}
			} else {
				if tzpolygon.Poly[1062].Contains(lat, lng) {
					return 35
				}
				if tzpolygon.Poly[1063].Contains(lat, lng) {
					return 35
				}
				if tzpolygon.Poly[1064].Contains(lat, lng) {
					return 35
				}
				if tzpolygon.Poly[1065].Contains(lat, lng) {
					return 35
				} else {
					return 30
				}
			}
		} else if lat < -2.513816 {
			return 35
		} else if lng < 25.251460 {
			if lat < -1.196180 {
				if tzpolygon.Poly[1066].Contains(lat, lng) {
					return 30
				} else {
					return 35
				}
			} else {
				if tzpolygon.Poly[1067].Contains(lat, lng) {
					return 35
				} else {
					return 30
				}
			}
		} else {
			return 35
		}
	} else if lng < 23.048844 {
		if lat < 2.756730 {
			if tzpolygon.Poly[1068].Contains(lat, lng) {
				return 35
			}
			if tzpolygon.Poly[1069].Contains(lat, lng) {
				return 35
			} else {
				return 30
			}
		} else if lng < 20.846227 {
			if tzpolygon.Poly[1070].Contains(lat, lng) {
				return 7
			}
			if tzpolygon.Poly[1071].Contains(lat, lng) {
				return 7
			} else {
				return 30
			}
		} else if lat < 4.074367 {
			if tzpolygon.Poly[1072].Contains(lat, lng) {
				return 35
			}
			if tzpolygon.Poly[1073].Contains(lat, lng) {
				return 35
			}
			if tzpolygon.Poly[1074].Contains(lat, lng) {
				return 35
			} else {
				return 30
			}
		} else {
			if tzpolygon.Poly[1075].Contains(lat, lng) {
				return 30
			}
			if tzpolygon.Poly[1076].Contains(lat, lng) {
				return 35
			} else {
				return 7
			}
		}
	} else if lat < 2.756730 {
		if tzpolygon.Poly[1077].Contains(lat, lng) {
			return 30
		}
		if tzpolygon.Poly[1078].Contains(lat, lng) {
			return 30
		} else {
			return 35
		}
	} else if lng < 25.251460 {
		if lat < 4.074367 {
			if tzpolygon.Poly[1079].Contains(lat, lng) {
				return 30
			}
			if tzpolygon.Poly[1080].Contains(lat, lng) {
				return 30
			} else {
				return 35
			}
		} else if lng < 24.150152 {
			if tzpolygon.Poly[1081].Contains(lat, lng) {
				return 35
			} else {
				return 7
			}
		} else {
			if tzpolygon.Poly[1082].Contains(lat, lng) {
				return 35
			} else {
				return 7
			}
		}
	} else if lat < 4.074367 {
		return 35
	} else if lng < 26.352768 {
		if lat < 4.733185 {
			return 35
		} else if lng < 25.802114 {
			if tzpolygon.Poly[1083].Contains(lat, lng) {
				return 35
			} else {
				return 7
			}
		} else {
			if tzpolygon.Poly[1084].Contains(lat, lng) {
				return 35
			}
			if tzpolygon.Poly[1085].Contains(lat, lng) {
				return 35
			} else {
				return 7
			}
		}
	} else {
		if tzpolygon.Poly[1086].Contains(lat, lng) {
			return 26
		}
		if tzpolygon.Poly[1087].Contains(lat, lng) {
			return 35
		} else {
			return 7
		}
	}
}
