package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call20(lat, lng float64) int {
	if lat < 53.363782 {
		if lng < -61.250000 {
			if lat < 32.591369 {
				return 296
			} else if lat < 48.481700 {
				if lng < -68.020224 {
					if lat < 43.613186 {
						return 153
					} else if lng < -71.405337 {
						if tzpolygon.Poly[1302].Contains(lat, lng) {
							return 193
						} else {
							return 153
						}
					} else if lat < 46.047443 {
						if tzpolygon.Poly[1303].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[1304].Contains(lat, lng) {
							return 193
						} else {
							return 153
						}
					} else {
						if tzpolygon.Poly[1305].Contains(lat, lng) {
							return 148
						}
						if tzpolygon.Poly[1306].Contains(lat, lng) {
							return 153
						} else {
							return 193
						}
					}
				} else if lng < -64.635112 {
					if lat < 45.838850 {
						if lng < -66.327668 {
							if tzpolygon.Poly[1307].Contains(lat, lng) {
								return 114
							}
							if tzpolygon.Poly[1308].Contains(lat, lng) {
								return 148
							} else {
								return 153
							}
						} else {
							if tzpolygon.Poly[1309].Contains(lat, lng) {
								return 148
							} else {
								return 114
							}
						}
					} else {
						if tzpolygon.Poly[1310].Contains(lat, lng) {
							return 153
						}
						if tzpolygon.Poly[1311].Contains(lat, lng) {
							return 193
						} else {
							return 148
						}
					}
				} else {
					if tzpolygon.Poly[1312].Contains(lat, lng) {
						return 148
					}
					if tzpolygon.Poly[1313].Contains(lat, lng) {
						return 193
					} else {
						return 114
					}
				}
			} else if lng < -68.020224 {
				return 193
			} else if lng < -64.635112 {
				if lat < 50.922741 {
					return 193
				} else if lng < -66.327668 {
					if lat < 52.143261 {
						if tzpolygon.Poly[1314].Contains(lat, lng) {
							return 107
						} else {
							return 193
						}
					} else if lng < -67.173946 {
						if tzpolygon.Poly[1315].Contains(lat, lng) {
							return 107
						} else {
							return 193
						}
					} else if lat < 52.753522 {
						if tzpolygon.Poly[1316].Contains(lat, lng) {
							return 193
						} else {
							return 107
						}
					} else {
						if tzpolygon.Poly[1317].Contains(lat, lng) {
							return 107
						}
						if tzpolygon.Poly[1318].Contains(lat, lng) {
							return 107
						} else {
							return 193
						}
					}
				} else if lat < 52.143261 {
					if tzpolygon.Poly[1319].Contains(lat, lng) {
						return 193
					} else {
						return 107
					}
				} else {
					if tzpolygon.Poly[1320].Contains(lat, lng) {
						return 193
					}
					if tzpolygon.Poly[1321].Contains(lat, lng) {
						return 193
					}
					if tzpolygon.Poly[1322].Contains(lat, lng) {
						return 193
					}
					if tzpolygon.Poly[1323].Contains(lat, lng) {
						return 193
					} else {
						return 107
					}
				}
			} else if lat < 50.922741 {
				return 193
			} else if lng < -62.942556 {
				if lat < 52.143261 {
					if tzpolygon.Poly[1324].Contains(lat, lng) {
						return 193
					} else {
						return 107
					}
				} else {
					if tzpolygon.Poly[1325].Contains(lat, lng) {
						return 193
					}
					if tzpolygon.Poly[1326].Contains(lat, lng) {
						return 193
					} else {
						return 107
					}
				}
			} else {
				if tzpolygon.Poly[1327].Contains(lat, lng) {
					return 193
				} else {
					return 107
				}
			}
		} else if lat < 44.250090 {
			return 114
		} else if lat < 47.365000 {
			if lng < -59.345249 {
				if lat < 46.471002 {
					if tzpolygon.Poly[1328].Contains(lat, lng) {
						return 105
					} else {
						return 114
					}
				} else {
					if tzpolygon.Poly[1329].Contains(lat, lng) {
						return 183
					} else {
						return 114
					}
				}
			} else if lng < -57.161134 {
				return 183
			} else if lng < -56.678682 {
				if lat < 47.171604 {
					return 143
				} else {
					return 183
				}
			} else {
				if tzpolygon.Poly[1330].Contains(lat, lng) {
					return 143
				} else {
					return 183
				}
			}
		} else {
			if tzpolygon.Poly[1331].Contains(lat, lng) {
				return 78
			}
			if tzpolygon.Poly[1332].Contains(lat, lng) {
				return 107
			}
			if tzpolygon.Poly[1333].Contains(lat, lng) {
				return 114
			} else {
				return 183
			}
		}
	} else if lat < 72.644741 {
		if lng < -60.758360 {
			if lat < 63.004262 {
				if lng < -67.774405 {
					if lat < 58.184022 {
						if tzpolygon.Poly[1334].Contains(lat, lng) {
							return 107
						}
						if tzpolygon.Poly[1335].Contains(lat, lng) {
							return 107
						} else {
							return 193
						}
					} else if lng < -71.282427 {
						if tzpolygon.Poly[1336].Contains(lat, lng) {
							return 193
						} else {
							return 126
						}
					} else if lat < 60.594142 {
						if lng < -69.528416 {
							if tzpolygon.Poly[1337].Contains(lat, lng) {
								return 126
							}
							if tzpolygon.Poly[1338].Contains(lat, lng) {
								return 126
							} else {
								return 193
							}
						} else {
							if tzpolygon.Poly[1339].Contains(lat, lng) {
								return 126
							}
							if tzpolygon.Poly[1340].Contains(lat, lng) {
								return 162
							} else {
								return 193
							}
						}
					} else {
						if tzpolygon.Poly[1341].Contains(lat, lng) {
							return 162
						}
						if tzpolygon.Poly[1342].Contains(lat, lng) {
							return 193
						} else {
							return 126
						}
					}
				} else if lat < 58.184022 {
					if lng < -64.266382 {
						if lat < 55.773902 {
							if lng < -66.020393 {
								if lat < 54.568842 {
									if lng < -66.897399 {
										if lat < 53.966312 {
											if tzpolygon.Poly[1343].Contains(lat, lng) {
												return 193
											} else {
												return 107
											}
										} else {
											if tzpolygon.Poly[1344].Contains(lat, lng) {
												return 193
											}
											if tzpolygon.Poly[1345].Contains(lat, lng) {
												return 193
											}
											if tzpolygon.Poly[1346].Contains(lat, lng) {
												return 193
											}
											if tzpolygon.Poly[1347].Contains(lat, lng) {
												return 193
											} else {
												return 107
											}
										}
									} else {
										if tzpolygon.Poly[1348].Contains(lat, lng) {
											return 193
										} else {
											return 107
										}
									}
								} else {
									if tzpolygon.Poly[1349].Contains(lat, lng) {
										return 107
									}
									if tzpolygon.Poly[1350].Contains(lat, lng) {
										return 107
									} else {
										return 193
									}
								}
							} else {
								if tzpolygon.Poly[1351].Contains(lat, lng) {
									return 193
								} else {
									return 107
								}
							}
						} else {
							if tzpolygon.Poly[1352].Contains(lat, lng) {
								return 107
							} else {
								return 193
							}
						}
					} else if lat < 55.773902 {
						if lng < -62.512371 {
							if lat < 54.568842 {
								return 107
							} else if lng < -63.389377 {
								if lat < 55.171372 {
									if tzpolygon.Poly[1353].Contains(lat, lng) {
										return 193
									} else {
										return 107
									}
								} else {
									if tzpolygon.Poly[1354].Contains(lat, lng) {
										return 193
									} else {
										return 107
									}
								}
							} else {
								if tzpolygon.Poly[1355].Contains(lat, lng) {
									return 193
								} else {
									return 107
								}
							}
						} else {
							return 107
						}
					} else if lng < -62.512371 {
						if lat < 56.978962 {
							if lng < -63.389377 {
								if lat < 56.376432 {
									if tzpolygon.Poly[1356].Contains(lat, lng) {
										return 193
									} else {
										return 107
									}
								} else {
									if tzpolygon.Poly[1357].Contains(lat, lng) {
										return 193
									} else {
										return 107
									}
								}
							} else {
								return 107
							}
						} else {
							if tzpolygon.Poly[1358].Contains(lat, lng) {
								return 193
							} else {
								return 107
							}
						}
					} else {
						return 107
					}
				} else if lng < -64.742671 {
					if lat < 60.594142 {
						if lng < -66.258538 {
							if tzpolygon.Poly[1359].Contains(lat, lng) {
								return 193
							} else {
								return 162
							}
						} else if lat < 59.389082 {
							if tzpolygon.Poly[1360].Contains(lat, lng) {
								return 107
							}
							if tzpolygon.Poly[1361].Contains(lat, lng) {
								return 162
							} else {
								return 193
							}
						} else {
							if tzpolygon.Poly[1362].Contains(lat, lng) {
								return 107
							}
							if tzpolygon.Poly[1363].Contains(lat, lng) {
								return 107
							}
							if tzpolygon.Poly[1364].Contains(lat, lng) {
								return 107
							}
							if tzpolygon.Poly[1365].Contains(lat, lng) {
								return 107
							}
							if tzpolygon.Poly[1366].Contains(lat, lng) {
								return 107
							}
							if tzpolygon.Poly[1367].Contains(lat, lng) {
								return 162
							} else {
								return 193
							}
						}
					} else {
						return 162
					}
				} else if lat < 60.594142 {
					if lng < -63.226804 {
						if lat < 59.389082 {
							if lng < -63.984737 {
								if tzpolygon.Poly[1368].Contains(lat, lng) {
									return 193
								}
								if tzpolygon.Poly[1369].Contains(lat, lng) {
									return 193
								} else {
									return 107
								}
							} else {
								if tzpolygon.Poly[1370].Contains(lat, lng) {
									return 193
								}
								if tzpolygon.Poly[1371].Contains(lat, lng) {
									return 193
								} else {
									return 107
								}
							}
						} else {
							if tzpolygon.Poly[1372].Contains(lat, lng) {
								return 162
							}
							if tzpolygon.Poly[1373].Contains(lat, lng) {
								return 193
							}
							if tzpolygon.Poly[1374].Contains(lat, lng) {
								return 193
							}
							if tzpolygon.Poly[1375].Contains(lat, lng) {
								return 193
							}
							if tzpolygon.Poly[1376].Contains(lat, lng) {
								return 193
							}
							if tzpolygon.Poly[1377].Contains(lat, lng) {
								return 193
							}
							if tzpolygon.Poly[1378].Contains(lat, lng) {
								return 193
							} else {
								return 107
							}
						}
					} else {
						return 107
					}
				} else {
					return 162
				}
			} else {
				if tzpolygon.Poly[1379].Contains(lat, lng) {
					return 126
				} else {
					return 162
				}
			}
		} else if lat < 60.352065 {
			return 106
		} else {
			return 107
		}
	} else if lng < -63.556823 {
		if tzpolygon.Poly[1380].Contains(lat, lng) {
			return 106
		}
		if tzpolygon.Poly[1381].Contains(lat, lng) {
			return 126
		}
		if tzpolygon.Poly[1382].Contains(lat, lng) {
			return 162
		} else {
			return 190
		}
	} else {
		if tzpolygon.Poly[1383].Contains(lat, lng) {
			return 162
		}
		if tzpolygon.Poly[1384].Contains(lat, lng) {
			return 190
		} else {
			return 106
		}
	}
}
