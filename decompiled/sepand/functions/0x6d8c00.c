// rea decompile_all
// name: main.(*Router).Attach
// address: 0x6d8c00
// body: available
// range: 0x6d8c00-0x6d91d8 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Restarted to delay deadcode elimination for space: stack */

void main___Router__Attach(main_Router *r,int lane,error ~r0)

{
  func____int__error_ *pfVar1;
  __interface___ a;
  error ~r0_00;
  undefined8 *extraout_RAX;
  int extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  runtime_funcval *extraout_RAX_02;
  runtime_funcval *extraout_RAX_03;
  runtime_funcval *fn;
  int extraout_RAX_04;
  undefined8 extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  undefined8 *extraout_RAX_07;
  undefined8 *extraout_RAX_08;
  undefined8 *extraout_RAX_09;
  int iVar2;
  context_CancelFunc **extraout_RCX;
  context_CancelFunc **extraout_RCX_00;
  context_CancelFunc **ppcVar3;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined8 uVar4;
  main_Router *extraout_RSI;
  void *in_RDI;
  void *extraout_RDI;
  void *~r0_01;
  void *~r0_02;
  undefined8 extraout_RDI_00;
  void *extraout_RDI_01;
  int extraout_R8;
  undefined8 extraout_R9;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  int unaff_R14;
  bool bVar5;
  undefined1 auVar6 [16];
  undefined1 uStack0000000000000000;
  string in_stack_ffffffffffffff88;
  context_Context in_stack_ffffffffffffff98;
  int in_stack_ffffffffffffffa8;
  undefined7 in_stack_ffffffffffffffb0;
  undefined1 uVar7;
  void *in_stack_ffffffffffffffb8;
  error ~r0_local;
  code *local_20;
  sync_Mutex *local_18;
  code **local_10;
  
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI_01;
  }
  LOCK();
  bVar5 = (r->mu).mu.state == 0;
  if (bVar5) {
    (r->mu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar5) {
    internal_sync___Mutex__lockSlow(&(r->mu).mu);
    in_RDI = extraout_RDI;
  }
  local_20 = main___Router__Attach_deferwrap1;
  local_18 = &r->mu;
  local_10 = &local_20;
  uVar7 = 1;
  if (((lane | 1U) != 1) && ((r->bulkCarriers != 2 || (lane != 2)))) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_09[1] = 0x13;
    *extraout_RAX_09 = &DAT_00760275;
    (**local_10)();
    return;
  }
  if (r->closed != false) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_08[1] = 0xd;
    *extraout_RAX_08 =
         "router closeddrain_ewma_msbulk_carrierscarrier_slotsgo_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read m..." /* TRUNCATED STRING LITERAL */
    ;
    (**local_10)();
    return;
  }
  if (2 < (uint)lane) {
    runtime_panicBounds();
    runtime_deferreturn();
    return;
  }
  if (r->active[lane] != false) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_07[1] = 0x1c;
    *extraout_RAX_07 = &DAT_00764e6c;
    (**local_10)();
    return;
  }
  if ((r->sending[lane] != false) || (r->receiving[lane] != false)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX[1] = 0x2a;
    *extraout_RAX = &DAT_0076d123;
    (**local_10)();
    return;
  }
  if ((((r->inbound == (main_Policy *)0x0) || (r->outbound == (main_Policy *)0x0)) ||
      (0x20e8 < r->mtu - 0x240U)) ||
     (((r->readPacket == (func___uint8___int__error_ **)0x0 ||
       (r->writePacket == (func___uint8___int__error_ **)0x0)) ||
      (r->discard == (func____int__error_ **)0x0)))) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_06[1] = 0x1c;
    *extraout_RAX_06 = &DAT_00764e88;
    (**local_10)();
    return;
  }
  if ((r->collectorError).tab != (internal_abi_ITab *)0x0) {
    main___Router__Attach_deferwrap1();
    return;
  }
  if (r->started == false) {
                    /* Unresolved local var: int dropped@[???]
                       Unresolved local var: error err@[???] */
    pfVar1 = *r->discard;
    auVar6 = (*pfVar1)((int)pfVar1,(error)in_stack_ffffffffffffff88);
    r->dropped = r->dropped + auVar6._0_8_;
    if (auVar6._8_8_ != 0) {
      a.cap = in_stack_ffffffffffffffa8;
      a.array = (interface___ *)in_stack_ffffffffffffff98.tab;
      a.len = (int)in_stack_ffffffffffffff98.data;
      ~r0_00.tab._7_1_ = uVar7;
      ~r0_00.tab._0_7_ = in_stack_ffffffffffffffb0;
      ~r0_00.data = in_stack_ffffffffffffffb8;
      fmt_errorf(in_stack_ffffffffffffff88,a,~r0_00);
      if (extraout_RAX_00 == 0) {
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_01);
        extraout_RAX_01[1] = 0x17;
        *extraout_RAX_01 = &DAT_00762365;
      }
      (**local_10)();
      return;
    }
    r->started = true;
    if (r->externalCollector == false) {
      sync___WaitGroup__Add(&r->wg,1);
      runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99d98,true,~r0_02);
      extraout_RAX_02->fn = (uintptr)main___Router__Attach_gowrap2;
      fn = extraout_RAX_02;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier1();
        *extraout_R11 = r;
        fn = extraout_RAX_03;
      }
      fn[1].fn = (uintptr)r;
      runtime_newproc(fn);
    }
  }
  main___flowQueue__clear(r->queue,lane,(int)r);
  r->carrierDiscardedPackets[lane] = r->carrierDiscardedPackets[lane] + extraout_RAX_04;
  iVar2 = lane << 4;
  context_WithCancel((context_Context)in_stack_ffffffffffffff88,in_stack_ffffffffffffff98,
                     (context_CancelFunc **)(r->ctx).tab);
  *(undefined8 *)((int)&r->laneContext[0].tab + iVar2) = extraout_RAX_05;
  if (runtime_writeBarrier._0_4_ == 0) {
    ppcVar3 = extraout_RCX;
    uVar4 = extraout_RBX;
  }
  else {
    runtime_gcWriteBarrier4();
    *extraout_R11_00 = extraout_RBX_00;
    extraout_R11_00[1] = extraout_RDI_00;
    extraout_R11_00[2] = extraout_RCX_00;
    extraout_R11_00[3] = extraout_R9;
    ppcVar3 = extraout_RCX_00;
    uVar4 = extraout_RBX_00;
    r = extraout_RSI;
    lane = extraout_R8;
  }
  *(undefined8 *)((int)&r->laneContext[0].data + iVar2) = uVar4;
  r->laneCancel[lane] = ppcVar3;
  r->active[lane] = true;
  if (r->bulkCarriers != 1) {
    ppcVar3 = (context_CancelFunc **)(uint)r->everAttached[lane];
    uVar7 = false;
    if (r->everAttached[lane] == false) goto LAB_006d8fc6;
  }
  uVar7 = SUB81(ppcVar3,0);
  r->generation[lane] = r->generation[lane] + 1;
LAB_006d8fc6:
  r->everAttached[lane] = true;
  runtime_selectnbsend
            ((runtime_hchan *)r->notify[lane],(void *)((int)register0x00000020 + -0x48),(bool)uVar7)
  ;
  (**local_10)();
  return;
}

