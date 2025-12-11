package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call23(lat, lng float64) int {
	if lng < 30.163676 {
		if lat < 48.491870 {
			if lng < 27.395058 {
				if lat < 46.956647 {
					return 326
				} else if lng < 26.010750 {
					if tzpolygon.Poly[1548].Contains(lat, lng) {
						return 326
					} else {
						return 339
					}
				} else if lat < 47.724259 {
					if tzpolygon.Poly[1549].Contains(lat, lng) {
						return 329
					} else {
						return 326
					}
				} else if lng < 26.702904 {
					if tzpolygon.Poly[1550].Contains(lat, lng) {
						return 329
					}
					if tzpolygon.Poly[1551].Contains(lat, lng) {
						return 339
					} else {
						return 326
					}
				} else if lat < 48.108064 {
					if tzpolygon.Poly[1552].Contains(lat, lng) {
						return 329
					} else {
						return 326
					}
				} else {
					if tzpolygon.Poly[1553].Contains(lat, lng) {
						return 326
					}
					if tzpolygon.Poly[1554].Contains(lat, lng) {
						return 339
					} else {
						return 329
					}
				}
			} else if lat < 46.956647 {
				if lng < 28.779367 {
					if lat < 46.189036 {
						if tzpolygon.Poly[1555].Contains(lat, lng) {
							return 326
						}
						if tzpolygon.Poly[1556].Contains(lat, lng) {
							return 339
						}
						if tzpolygon.Poly[1557].Contains(lat, lng) {
							return 339
						} else {
							return 329
						}
					} else {
						if tzpolygon.Poly[1558].Contains(lat, lng) {
							return 329
						} else {
							return 326
						}
					}
				} else if lat < 46.189036 {
					if tzpolygon.Poly[1559].Contains(lat, lng) {
						return 326
					}
					if tzpolygon.Poly[1560].Contains(lat, lng) {
						return 329
					}
					if tzpolygon.Poly[1561].Contains(lat, lng) {
						return 329
					} else {
						return 339
					}
				} else if lng < 29.471522 {
					if tzpolygon.Poly[1562].Contains(lat, lng) {
						return 339
					} else {
						return 329
					}
				} else {
					if tzpolygon.Poly[1563].Contains(lat, lng) {
						return 329
					} else {
						return 339
					}
				}
			} else if lng < 28.779367 {
				if lat < 47.724259 {
					if tzpolygon.Poly[1564].Contains(lat, lng) {
						return 326
					} else {
						return 329
					}
				} else {
					if tzpolygon.Poly[1565].Contains(lat, lng) {
						return 339
					} else {
						return 329
					}
				}
			} else {
				if tzpolygon.Poly[1566].Contains(lat, lng) {
					return 329
				} else {
					return 339
				}
			}
		} else if lng < 27.395058 {
			if tzpolygon.Poly[1567].Contains(lat, lng) {
				return 339
			} else {
				return 348
			}
		} else if lat < 51.108601 {
			return 339
		} else if lng < 28.779367 {
			if tzpolygon.Poly[1568].Contains(lat, lng) {
				return 348
			} else {
				return 339
			}
		} else {
			if tzpolygon.Poly[1569].Contains(lat, lng) {
				return 348
			}
			if tzpolygon.Poly[1570].Contains(lat, lng) {
				return 348
			} else {
				return 339
			}
		}
	} else if lat < 48.144930 {
		if lng < 30.351124 {
			return 339
		} else if lng < 35.289352 {
			if lng < 32.820238 {
				if tzpolygon.Poly[1571].Contains(lat, lng) {
					return 361
				} else {
					return 339
				}
			} else if lat < 46.783177 {
				if tzpolygon.Poly[1572].Contains(lat, lng) {
					return 361
				}
				if tzpolygon.Poly[1573].Contains(lat, lng) {
					return 376
				} else {
					return 339
				}
			} else {
				if tzpolygon.Poly[1574].Contains(lat, lng) {
					return 376
				} else {
					return 339
				}
			}
		} else if lng < 37.758466 {
			if lat < 46.783177 {
				if tzpolygon.Poly[1575].Contains(lat, lng) {
					return 339
				}
				if tzpolygon.Poly[1576].Contains(lat, lng) {
					return 339
				}
				if tzpolygon.Poly[1577].Contains(lat, lng) {
					return 361
				}
				if tzpolygon.Poly[1578].Contains(lat, lng) {
					return 376
				} else {
					return 350
				}
			} else if lng < 36.523909 {
				if tzpolygon.Poly[1579].Contains(lat, lng) {
					return 376
				} else {
					return 339
				}
			} else {
				if tzpolygon.Poly[1580].Contains(lat, lng) {
					return 350
				}
				if tzpolygon.Poly[1581].Contains(lat, lng) {
					return 376
				} else {
					return 339
				}
			}
		} else {
			if tzpolygon.Poly[1582].Contains(lat, lng) {
				return 339
			} else {
				return 350
			}
		}
	} else if lng < 35.195628 {
		if lat < 50.935131 {
			return 339
		} else if lng < 32.679652 {
			if lat < 52.330231 {
				if lng < 31.421664 {
					if tzpolygon.Poly[1583].Contains(lat, lng) {
						return 339
					} else {
						return 348
					}
				} else {
					if tzpolygon.Poly[1584].Contains(lat, lng) {
						return 339
					}
					if tzpolygon.Poly[1585].Contains(lat, lng) {
						return 348
					} else {
						return 350
					}
				}
			} else if lng < 31.421664 {
				if tzpolygon.Poly[1586].Contains(lat, lng) {
					return 350
				} else {
					return 348
				}
			} else if lat < 53.027782 {
				if tzpolygon.Poly[1587].Contains(lat, lng) {
					return 339
				}
				if tzpolygon.Poly[1588].Contains(lat, lng) {
					return 348
				} else {
					return 350
				}
			} else {
				if tzpolygon.Poly[1589].Contains(lat, lng) {
					return 350
				}
				if tzpolygon.Poly[1590].Contains(lat, lng) {
					return 350
				}
				if tzpolygon.Poly[1591].Contains(lat, lng) {
					return 350
				}
				if tzpolygon.Poly[1592].Contains(lat, lng) {
					return 350
				} else {
					return 348
				}
			}
		} else if lat < 52.330231 {
			if lng < 33.937640 {
				if tzpolygon.Poly[1593].Contains(lat, lng) {
					return 339
				} else {
					return 350
				}
			} else if lat < 51.632681 {
				if tzpolygon.Poly[1594].Contains(lat, lng) {
					return 350
				} else {
					return 339
				}
			} else {
				if tzpolygon.Poly[1595].Contains(lat, lng) {
					return 350
				} else {
					return 339
				}
			}
		} else {
			if tzpolygon.Poly[1596].Contains(lat, lng) {
				return 339
			}
			if tzpolygon.Poly[1597].Contains(lat, lng) {
				return 339
			}
			if tzpolygon.Poly[1598].Contains(lat, lng) {
				return 348
			}
			if tzpolygon.Poly[1599].Contains(lat, lng) {
				return 348
			} else {
				return 350
			}
		}
	} else if lat < 50.935131 {
		if lng < 37.711604 {
			if tzpolygon.Poly[1600].Contains(lat, lng) {
				return 350
			} else {
				return 339
			}
		} else if lat < 49.540031 {
			if tzpolygon.Poly[1601].Contains(lat, lng) {
				return 350
			} else {
				return 339
			}
		} else {
			if tzpolygon.Poly[1602].Contains(lat, lng) {
				return 339
			} else {
				return 350
			}
		}
	} else {
		if tzpolygon.Poly[1603].Contains(lat, lng) {
			return 339
		} else {
			return 350
		}
	}
}
