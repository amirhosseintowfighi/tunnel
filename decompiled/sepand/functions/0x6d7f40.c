// rea decompile_all
// name: main.NewRouter
// address: 0x6d7f40
// body: available
// range: 0x6d7f40-0x6d839b inclusive
// range: 0x6d83a0-0x6d87bd inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_NewRouter(os_File *tun,main_Policy *inbound,main_Policy *outbound,float64 rateMbps,int mtu
                   ,int batchBytes,__bool adaptiveQueueShrink,main_Router *~r0)

{
  context_Context parent;
  string key;
  string key_00;
  string key_01;
  string key_02;
  string key_03;
  string key_04;
  string key_05;
  __bool adaptiveQueueShrink_00;
  context_Context ctx;
  main_adaptiveBudget ~r0_00;
  undefined8 extraout_RAX;
  internal_runtime_maps_Map *~r0_01;
  internal_runtime_maps_Map *m;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  internal_runtime_maps_Map *extraout_RAX_03;
  internal_runtime_maps_Map *m_00;
  undefined8 *extraout_RAX_04;
  undefined8 *extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  undefined8 *extraout_RAX_07;
  internal_runtime_maps_Map *extraout_RAX_08;
  internal_runtime_maps_Map *extraout_RAX_09;
  internal_runtime_maps_Map *extraout_RAX_10;
  internal_runtime_maps_Map *piVar1;
  uintptr extraout_RAX_11;
  uintptr extraout_RAX_12;
  uintptr uVar2;
  runtime_hchan *~r0_02;
  int extraout_RAX_13;
  int extraout_RAX_14;
  int iVar3;
  undefined8 extraout_RAX_15;
  undefined8 extraout_RAX_16;
  undefined8 extraout_RAX_17;
  undefined8 extraout_RAX_18;
  undefined8 uVar4;
  undefined8 *extraout_RAX_19;
  undefined8 *extraout_RAX_20;
  undefined8 *extraout_RAX_21;
  undefined8 *extraout_RAX_22;
  undefined8 *extraout_RAX_23;
  undefined8 *extraout_RAX_24;
  undefined8 *puVar5;
  undefined8 extraout_RCX;
  uint64 uVar6;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  internal_runtime_maps_Map *extraout_RCX_02;
  internal_runtime_maps_Map *piVar7;
  runtime_hchan *~r0_03;
  runtime_hchan *~r0_04;
  runtime_hchan *~r0_05;
  int extraout_RCX_03;
  uint64 uVar8;
  void *~r0_06;
  void *~r0_07;
  void *dst;
  uintptr extraout_RSI;
  undefined8 extraout_RSI_00;
  undefined8 extraout_RSI_01;
  undefined8 extraout_RSI_02;
  undefined8 extraout_RSI_03;
  undefined8 extraout_RDI;
  void *extraout_RDI_00;
  void *extraout_RDI_01;
  void *pvVar9;
  undefined8 extraout_R8;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  uintptr *extraout_R11_02;
  undefined8 *extraout_R11_03;
  undefined8 *extraout_R11_04;
  undefined8 *extraout_R11_05;
  undefined8 *extraout_R11_06;
  undefined8 *extraout_R11_07;
  undefined8 *extraout_R11_08;
  int unaff_R14;
  int iStack0000000000000028;
  int iStack0000000000000030;
  main_Router *pmStack0000000000000038;
  internal_abi_ITab *in_stack_fffffffffffffe98;
  void *in_stack_fffffffffffffea0;
  internal_abi_ITab *in_stack_fffffffffffffea8;
  void *in_stack_fffffffffffffeb0;
  undefined8 in_stack_fffffffffffffeb8;
  undefined8 in_stack_fffffffffffffec0;
  undefined8 in_stack_fffffffffffffec8;
  undefined8 in_stack_fffffffffffffed0;
  undefined8 in_stack_fffffffffffffed8;
  undefined8 in_stack_fffffffffffffee0;
  undefined8 in_stack_fffffffffffffee8;
  undefined8 in_stack_fffffffffffffef0;
  undefined8 in_stack_fffffffffffffef8;
  undefined8 in_stack_ffffffffffffff00;
  undefined1 in_stack_ffffffffffffff08 [24];
  undefined1 auStack_de [30];
  uintptr ctx_itab;
  uint8 *ctx_data;
  internal_abi_ITab *local_78;
  void *pvStack_70;
  internal_abi_ITab *local_68;
  void *pvStack_60;
  undefined8 local_58;
  undefined8 uStack_50;
  undefined8 local_48;
  undefined8 uStack_40;
  undefined8 local_38;
  undefined8 uStack_30;
  undefined8 local_28;
  undefined8 uStack_20;
  undefined8 local_18;
  undefined8 uStack_10;
  
  iStack0000000000000030 = batchBytes;
  iStack0000000000000028 = mtu;
  pmStack0000000000000038 = ~r0;
                    /* Unresolved local var: context.CancelFunc * * cancel@[???]
                       Unresolved local var: main.Router * r@[???]
                       Unresolved local var: context.Context ctx@[???] */
  while (auStack_de + -10 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  if (((double)rateMbps <= 0.0) || (1.79769313486232e+308 < ABS((double)rateMbps))) {
    rateMbps = 100.0;
  }
  parent.data = in_stack_fffffffffffffea0;
  parent.tab = in_stack_fffffffffffffe98;
  ctx.data = in_stack_fffffffffffffeb0;
  ctx.tab = in_stack_fffffffffffffea8;
  context_WithCancel(parent,ctx,(context_CancelFunc **)&PTR_DAT_00ad39e0);
                    /* Unresolved local var: main.flowQueue * q@[???] */
  uVar6 = (uint64)((double)rateMbps * 125000.0 * 0.2);
  runtime_newobject((internal_abi_Type *)&DAT_00ac90f0,~r0_06);
  if (0x400000 < (int)uVar6) {
    uVar6 = 0x400000;
  }
  uVar8 = 0x10000;
  if (0x10000 < (int)uVar6) {
    uVar8 = uVar6;
  }
  ~r0_01[9].used = uVar8;
  ~r0_01[9].seed = 0x10000;
  ~r0_01[9].dirPtr = (void *)0x77359400;
  ~r0_01[9].dirLen = 100000000;
  runtime_makemap_small(~r0_01);
  key.len = (int)in_stack_fffffffffffffea0;
  key.str = (uint8 *)in_stack_fffffffffffffe98;
  runtime_mapassign_faststr((internal_abi_MapType *)&DAT_00a6b890,m,key,&DAT_0075bd6b);
  *extraout_RAX_00 = 0;
  key_00.len = (int)in_stack_fffffffffffffea0;
  key_00.str = (uint8 *)in_stack_fffffffffffffe98;
  runtime_mapassign_faststr((internal_abi_MapType *)&DAT_00a6b890,m,key_00,&DAT_0075b0c5);
  *extraout_RAX_01 = 0;
  key_01.len = (int)in_stack_fffffffffffffea0;
  key_01.str = (uint8 *)in_stack_fffffffffffffe98;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b890,m,key_01,
             "flowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
            );
  *extraout_RAX_02 = 0;
  if (runtime_writeBarrier._0_4_ == 0) {
    piVar1 = ~r0_01;
  }
  else {
    runtime_gcWriteBarrier2();
    *extraout_R11 = m;
    extraout_R11[1] = extraout_RCX_00;
    piVar1 = extraout_RAX_03;
  }
  piVar1[10].used = (uint64)m;
  runtime_makemap_small(piVar1);
  key_02.len = (int)in_stack_fffffffffffffea0;
  key_02.str = (uint8 *)in_stack_fffffffffffffe98;
  runtime_mapassign_faststr((internal_abi_MapType *)&DAT_00a6b890,m_00,key_02,&DAT_0075bd73);
  *extraout_RAX_04 = 0;
  key_03.len = (int)in_stack_fffffffffffffea0;
  key_03.str = (uint8 *)in_stack_fffffffffffffe98;
  runtime_mapassign_faststr((internal_abi_MapType *)&DAT_00a6b890,m_00,key_03,&DAT_0075d2f0);
  *extraout_RAX_05 = 0;
  key_04.len = (int)in_stack_fffffffffffffea0;
  key_04.str = (uint8 *)in_stack_fffffffffffffe98;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b890,m_00,key_04,
             "bulk_overflowrouter closeddrain_ewma_msbulk_carrierscarrier_slotsgo_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (ded..." /* TRUNCATED STRING LITERAL */
            );
  *extraout_RAX_06 = 0;
  key_05.len = (int)in_stack_fffffffffffffea0;
  key_05.str = (uint8 *)in_stack_fffffffffffffe98;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b890,m_00,key_05,
             "priority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed profileexec format errorpermission deniedno data availablestale file handlewrong medium typecontainermaxprocsgoroutine profileAllThreadsSyscallGC assist markingselect (no cases)sync.RWMutex.Lockwait for GC cycletrace proc statusSIGINT: interruptSIGBUS: bus errorSIGCONT: continuesync.(*Cond).Wait: missing method invalid addrBytesinvalid wordBytesnotetsleepg on g0bad TinySizeClassimmortal metadataruntime: pointer g already scannedmark - bad statusscanObject n == 0swept cached spanmarkBits overflowruntime: summary[runtime: level = , p.searchAddr = futexwakeup addr=, 0, {interval: {ns}}, nil) errno=results: got {r1=removed GODEBUG \"thread exhaustionlocked m0 woke upentersyscallblock spinningthreads=gp.waiting != niltaggedPointerPackunknown caller pcstack: frame={sp:trace arena allocruntime: nameOff runtime: typeOff runtime: textOff decryption failedhandshake failureillegal parametermissing extensionunrecognized nameat start of valueinvalid bit size unknown type kind has invalid namereflect: call of reflect.Value.Capreflect.Value.Lenreflect: New(nil)1192092895507812559604644775390625 from a write of urlmaxqueryparamsmultipartmaxpartsinvalid stream IDNewConnContextKeyCOMPRESSION_ERRORENHANCE_YOUR_CALMHTTP_1_1_REQUIREDHEADER_TABLE_SIZEframe_ping_lengthtruncated headersbogus greeting %qreset_idle_streamtransfer-encodingwinreadlinkvolume/etc/ssl/cert.peminvalid BMPStringinvalid IA5Stringunexpected resultunsupported curve060102150405Z0700BUG: invalid kindAppendText methodunknown option %Tif-modified-sincex-forwarded-proto%%!%c(big.Int=%s)divisor too largeinteger too largeKAS-ECC-SSC P-256mlkem: PCT failedinvalid pool HELLOcarrier_sent_bytesinvalid shape ratepage exceeds boundacti..." /* TRUNCATED STRING LITERAL */
            );
  *extraout_RAX_07 = 0;
  if (runtime_writeBarrier._0_4_ == 0) {
    piVar1 = ~r0_01;
  }
  else {
    pvVar9 = ~r0_01[10].dirPtr;
    runtime_gcWriteBarrier3();
    *extraout_R11_00 = m_00;
    extraout_R11_00[1] = extraout_RCX_01;
    extraout_R11_00[2] = pvVar9;
    piVar1 = extraout_RAX_08;
  }
  piVar1[10].seed = (uintptr)m_00;
  piVar1[10].dirPtr = &PTR_time_Now_00ad4e78;
  piVar1[7].dirLen = 1;
  runtime_makemap_small(piVar1);
  if (runtime_writeBarrier._0_4_ == 0) {
    piVar1 = extraout_RAX_09;
    piVar7 = ~r0_01;
  }
  else {
    uVar6 = ~r0_01->used;
    runtime_gcWriteBarrier2();
    *extraout_R11_01 = extraout_RAX_10;
    extraout_R11_01[1] = uVar6;
    piVar1 = extraout_RAX_10;
    piVar7 = extraout_RCX_02;
  }
  piVar7->used = (uint64)piVar1;
  runtime_makemap_small(piVar1);
  uVar2 = extraout_RAX_11;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_02 = extraout_RAX_12;
    extraout_R11_02[1] = extraout_RSI;
    uVar2 = extraout_RAX_12;
  }
  ~r0_01->seed = uVar2;
  adaptiveQueueShrink_00.len = (int)in_stack_fffffffffffffea0;
  adaptiveQueueShrink_00.array = (bool *)in_stack_fffffffffffffe98;
  adaptiveQueueShrink_00.cap = (int)in_stack_fffffffffffffea8;
  ~r0_00.minimum = in_stack_fffffffffffffeb8;
  ~r0_00.rate = (float64)in_stack_fffffffffffffeb0;
  ~r0_00.maximum = in_stack_fffffffffffffec0;
  ~r0_00.limit = in_stack_fffffffffffffec8;
  ~r0_00.batch = in_stack_fffffffffffffed0;
  ~r0_00.batchMax = in_stack_fffffffffffffed8;
  ~r0_00.changed.wall = in_stack_fffffffffffffee0;
  ~r0_00.changed.ext = in_stack_fffffffffffffee8;
  ~r0_00.changed.loc = (time_Location *)in_stack_fffffffffffffef0;
  ~r0_00.lastSlow.wall = in_stack_fffffffffffffef8;
  ~r0_00.lastSlow.ext = in_stack_ffffffffffffff00;
  ~r0_00.lastSlow.loc = (time_Location *)in_stack_ffffffffffffff08._0_8_;
  ~r0_00.ewmaMS = (float64)in_stack_ffffffffffffff08._8_8_;
  ~r0_00.adjustments = in_stack_ffffffffffffff08._16_8_;
  main_newAdaptiveBudget(rateMbps,iStack0000000000000030,adaptiveQueueShrink_00,~r0_00);
  local_78 = in_stack_fffffffffffffe98;
  pvStack_70 = in_stack_fffffffffffffea0;
  local_68 = in_stack_fffffffffffffea8;
  pvStack_60 = in_stack_fffffffffffffeb0;
  local_58 = in_stack_fffffffffffffeb8;
  uStack_50 = in_stack_fffffffffffffec0;
  local_48 = in_stack_fffffffffffffec8;
  uStack_40 = in_stack_fffffffffffffed0;
  local_38 = in_stack_fffffffffffffed8;
  uStack_30 = in_stack_fffffffffffffee0;
  local_28 = in_stack_fffffffffffffee8;
  uStack_20 = in_stack_fffffffffffffef0;
  local_18 = in_stack_fffffffffffffef8;
  uStack_10 = in_stack_ffffffffffffff00;
  runtime_makechan((internal_abi_ChanType *)&DAT_00a64088,0,~r0_03);
  runtime_newobject((internal_abi_Type *)&DAT_00acd5c0,~r0_07);
  iVar3 = extraout_RAX_13;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier3();
    *extraout_R11_03 = tun;
    extraout_R11_03[1] = inbound;
    extraout_R11_03[2] = outbound;
    iVar3 = extraout_RAX_14;
  }
  *(os_File **)(iVar3 + 0x20) = tun;
  *(main_Policy **)(iVar3 + 0x28) = inbound;
  *(main_Policy **)(iVar3 + 0x30) = outbound;
  *(int *)(iVar3 + 0x38) = iStack0000000000000028;
  if (runtime_writeBarrier._0_4_ != 0) {
    uVar4 = *(undefined8 *)(iVar3 + 0x150);
    runtime_gcWriteBarrier7();
    *extraout_R11_04 = ~r0_01;
    extraout_R11_04[1] = ~r0_06;
    extraout_R11_04[2] = uVar4;
    extraout_R11_04[3] = extraout_RCX;
    extraout_R11_04[4] = extraout_RSI_00;
    extraout_R11_04[5] = ~r0_02;
    extraout_R11_04[6] = extraout_RDI;
    runtime_wbMove((internal_abi_Type *)&DAT_00ac3b70,dst,&local_78);
  }
  *(internal_runtime_maps_Map **)(iVar3 + 0x48) = ~r0_01;
  *(internal_abi_ITab **)(iVar3 + 0x50) = local_78;
  *(void **)(iVar3 + 0x58) = pvStack_70;
  *(internal_abi_ITab **)(iVar3 + 0x60) = local_68;
  *(void **)(iVar3 + 0x68) = pvStack_60;
  *(undefined8 *)(iVar3 + 0x70) = local_58;
  *(undefined8 *)(iVar3 + 0x78) = uStack_50;
  *(undefined8 *)(iVar3 + 0x80) = local_48;
  *(undefined8 *)(iVar3 + 0x88) = uStack_40;
  *(undefined8 *)(iVar3 + 0x90) = local_38;
  *(undefined8 *)(iVar3 + 0x98) = uStack_30;
  *(undefined8 *)(iVar3 + 0xa0) = local_28;
  *(undefined8 *)(iVar3 + 0xa8) = uStack_20;
  *(undefined8 *)(iVar3 + 0xb0) = local_18;
  *(undefined8 *)(iVar3 + 0xb8) = uStack_10;
  *(undefined8 *)(iVar3 + 0x148) = extraout_RAX;
  *(void **)(iVar3 + 0x150) = ~r0_06;
  *(undefined8 *)(iVar3 + 0x158) = extraout_RCX;
  *(runtime_hchan **)(iVar3 + 0x1d0) = ~r0_02;
  *(undefined8 *)(iVar3 + 0x230) = 1;
  runtime_makechan((internal_abi_ChanType *)&DAT_00a64088,1,~r0_02);
  runtime_makechan((internal_abi_ChanType *)&DAT_00a64088,1,~r0_04);
  runtime_makechan((internal_abi_ChanType *)&DAT_00a64088,1,~r0_05);
  uVar4 = extraout_RAX_17;
  pvVar9 = extraout_RDI_00;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier6();
    *extraout_R11_05 = extraout_RAX_15;
    extraout_R11_05[1] = extraout_RSI_01;
    extraout_R11_05[2] = extraout_RAX_16;
    extraout_R11_05[3] = extraout_RDI_01;
    extraout_R11_05[4] = extraout_RAX_18;
    extraout_R11_05[5] = extraout_R8;
    uVar4 = extraout_RAX_18;
    pvVar9 = extraout_RDI_01;
  }
  *(undefined8 *)(iVar3 + 0x130) = extraout_RAX_15;
  *(undefined8 *)(iVar3 + 0x138) = extraout_RAX_16;
  *(undefined8 *)(iVar3 + 0x140) = uVar4;
  if (tun != (os_File *)0x0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99b98,true,pvVar9);
    *extraout_RAX_19 = os___File__Read_fm;
    puVar5 = extraout_RAX_19;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier3();
      *extraout_R11_06 = tun;
      extraout_R11_06[1] = extraout_RAX_20;
      extraout_R11_06[2] = extraout_RSI_02;
      puVar5 = extraout_RAX_20;
    }
    puVar5[1] = tun;
    *(undefined8 **)(iVar3 + 400) = puVar5;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99e18,true,tun);
    *extraout_RAX_21 = main_NewRouter_func1;
    puVar5 = extraout_RAX_21;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier3();
      *extraout_R11_07 = tun;
      extraout_R11_07[1] = extraout_RAX_22;
      extraout_R11_07[2] = extraout_RSI_03;
      puVar5 = extraout_RAX_22;
    }
    puVar5[1] = tun;
    *(undefined8 **)(iVar3 + 0x1a0) = puVar5;
    runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00aa7f28,true,tun);
    *extraout_RAX_23 = main_NewRouter_func2;
    if (runtime_writeBarrier._0_4_ == 0) {
      puVar5 = extraout_RAX_23;
    }
    else {
      uVar4 = *(undefined8 *)(iVar3 + 0x1a8);
      runtime_gcWriteBarrier3();
      *extraout_R11_08 = tun;
      extraout_R11_08[1] = extraout_RAX_24;
      extraout_R11_08[2] = uVar4;
      puVar5 = extraout_RAX_24;
      iVar3 = extraout_RCX_03;
    }
    puVar5[1] = tun;
    puVar5[2] = iStack0000000000000028;
    *(undefined8 **)(iVar3 + 0x1a8) = puVar5;
  }
  return;
}

