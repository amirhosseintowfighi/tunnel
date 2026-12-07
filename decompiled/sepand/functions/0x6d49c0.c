// rea decompile_all
// name: main.(*PoolRouter).collect
// address: 0x6d49c0
// body: available
// range: 0x6d49c0-0x6d525c inclusive
// range: 0x6d5260-0x6d545b inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x006d5265) */

void main___PoolRouter__collect(main_PoolRouter *p)

{
  sync_Mutex *psVar1;
  uint64 (*pauVar2) [3];
  ____uint8 *p_Var3;
  uint64 uVar4;
  error err;
  ____uint8 _Var5;
  __uint8 _Var6;
  __uint8 packet;
  __uint8 packet_00;
  runtime_slice ~r0;
  error target;
  error eVar7;
  error eVar8;
  string ~r1;
  uint64 generation [3];
  char extraout_AL;
  char extraout_AL_00;
  uint8 *extraout_RAX;
  uint64 (*extraout_RAX_00) [3];
  ____uint8 *extraout_RAX_01;
  __uint8 *extraout_RAX_02;
  __uint8 *extraout_RAX_03;
  uint8 *puVar9;
  __uint8 *extraout_RAX_04;
  uint extraout_RAX_05;
  uint extraout_RAX_06;
  __uint8 *extraout_RAX_07;
  __uint8 *extraout_RAX_08;
  __uint8 *extraout_RAX_09;
  __uint8 *p_Var10;
  undefined8 extraout_RAX_10;
  uint uVar11;
  uint extraout_RCX;
  uint8 *extraout_RCX_00;
  int extraout_RCX_01;
  uint8 *extraout_RCX_02;
  uint64 (*pauVar12) [3];
  uint extraout_RBX;
  uintptr extraout_RBX_00;
  uint uVar13;
  uint extraout_RBX_01;
  uint extraout_RBX_02;
  uintptr uVar14;
  sdword sVar15;
  int iVar16;
  int extraout_RSI;
  uint8 *extraout_RSI_00;
  undefined8 extraout_RSI_01;
  int extraout_RSI_02;
  ____uint8 *extraout_RSI_03;
  ____uint8 *p_Var17;
  void *in_RDI;
  void *~r0_00;
  void *extraout_RDI;
  void *~r0_01;
  ____uint8 *extraout_RDI_00;
  uintptr extraout_RDI_01;
  void *extraout_RDI_02;
  undefined8 extraout_R8;
  main_Router **ppmVar18;
  ____uint8 *extraout_R8_00;
  undefined8 extraout_R8_01;
  undefined8 extraout_R8_02;
  uint uVar19;
  undefined8 *extraout_R11;
  main_Router *pmVar20;
  uint uVar21;
  int iVar22;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  undefined8 *extraout_R11_03;
  internal_sync_Mutex *m;
  uint uVar23;
  int unaff_R14;
  bool bVar24;
  internal_abi_ITab *in_stack_fffffffffffffe50;
  void *in_stack_fffffffffffffe58;
  internal_abi_ITab *in_stack_fffffffffffffe60;
  internal_abi_ITab *in_stack_fffffffffffffe68;
  void *in_stack_fffffffffffffe70;
  uint64 in_stack_fffffffffffffe78;
  uint local_168;
  uint local_160;
  int local_158;
  int packets_len;
  int packets_cap;
  int packet_len;
  int packet_cap;
  int group_len;
  int group_cap;
  uintptr err_itab;
  int buffer_len;
  internal_abi_ITab *local_110;
  void *pvStack_108;
  internal_abi_ITab *piStack_100;
  uint64 local_f8 [3];
  int local_e0;
  int local_d8;
  uint local_d0;
  uint local_c8;
  uint local_c0;
  main_Router *local_b8;
  main_Router *local_b0;
  __uint8 *packets_ptr;
  uint8 *packet_ptr;
  internal_sync_Mutex *local_98;
  internal_sync_Mutex *local_90;
  ____uint8 *groups_ptr;
  __uint8 *group_ptr;
  uint64 (*generations_ptr) [3];
  uint8 *err_data;
  __uint8 local_68;
  ____uint8 local_50;
  code *local_38;
  sync_WaitGroup *local_30;
  ____uint8 *local_28;
  main_Router **local_20;
  uint8 *local_18;
  code **local_10;
  
                    /* Unresolved local var: []uint8 buffer@[???]
                       Unresolved local var: [][3]uint64 generations@[???]
                       Unresolved local var: [][][]uint8 groups@[???] */
  while (&group_len <= *(int **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI_02;
  }
  local_38 = main___PoolRouter__collect_deferwrap1;
  local_30 = &p->wg;
  local_10 = &local_38;
  if ((p->children).len == 0) {
LAB_006d5434:
    runtime_panicBounds();
    runtime_deferreturn();
    return;
  }
  buffer_len = (*(p->children).array)->mtu + 1;
  runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,buffer_len,buffer_len,in_RDI);
  local_c0 = (p->children).len;
  local_18 = extraout_RAX;
  if (local_c0 < 2) {
    generations_ptr = &local_f8;
    ~r0_01 = ~r0_00;
  }
  else {
    runtime_makeslice((internal_abi_Type *)&DAT_00a5f3a0,local_c0,local_c0,~r0_00);
                    /* Unresolved local var: [][]uint8 packets@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: main.Router * r@[???]
                       Unresolved local var: int slot@[???] */
                    /* Unresolved local var: int n@[???] */
    generations_ptr = extraout_RAX_00;
    ~r0_01 = extraout_RDI;
  }
  local_c8 = (p->children).len;
  if (local_c8 < 2) {
    local_50.array = (__uint8 *)0x0;
    p_Var17 = &local_50;
  }
  else {
    runtime_makeslice((internal_abi_Type *)&DAT_00a61078,local_c8,local_c8,~r0_01);
                    /* Unresolved local var: int slot@[???] */
    p_Var17 = extraout_RAX_01;
  }
  groups_ptr = p_Var17;
  for (iVar22 = 0; iVar22 < (int)local_c8; iVar22 = iVar22 + 1) {
    local_158 = iVar22;
    runtime_makeslice((internal_abi_Type *)&DAT_00a63b58,0,0x20,p_Var17);
    iVar22 = local_158;
    iVar16 = local_158 * 3;
    groups_ptr[local_158].len = 0;
    groups_ptr[local_158].cap = 0x20;
    p_Var10 = extraout_RAX_02;
    p_Var17 = groups_ptr;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier2();
      *extraout_R11 = extraout_RAX_03;
      extraout_R11[1] = extraout_R8;
      p_Var10 = extraout_RAX_03;
      iVar16 = extraout_RSI;
      p_Var17 = extraout_RDI_00;
    }
    (&p_Var17->array)[iVar16] = p_Var10;
  }
  do {
    ppmVar18 = (p->children).array;
    uVar13 = (p->children).len;
    uVar19 = 0;
    puVar9 = local_18;
    uVar11 = local_c0;
    pauVar12 = generations_ptr;
    local_d0 = uVar13;
    local_20 = ppmVar18;
    while ((int)uVar19 < (int)uVar13) {
      pmVar20 = ppmVar18[uVar19];
      m = &(pmVar20->mu).mu;
      LOCK();
      bVar24 = (pmVar20->mu).mu.state == 0;
      if (bVar24) {
        (pmVar20->mu).mu.state = 1;
      }
      UNLOCK();
      local_160 = uVar19;
      if (!bVar24) {
        local_b0 = pmVar20;
        local_90 = m;
        internal_sync___Mutex__lockSlow(m);
                    /* Unresolved local var: int32 new@[???] */
        uVar11 = local_c0;
        pauVar12 = generations_ptr;
        ppmVar18 = local_20;
        uVar13 = local_d0;
        pmVar20 = local_b0;
        m = local_90;
        puVar9 = local_18;
      }
      if (uVar11 <= local_160) goto LAB_006d542f;
      pauVar2 = pauVar12 + local_160;
      uVar4 = pmVar20->generation[1];
      (*pauVar2)[0] = pmVar20->generation[0];
      (*pauVar2)[1] = uVar4;
      uVar4 = pmVar20->generation[2];
      (*pauVar2)[1] = pmVar20->generation[1];
      (*pauVar2)[2] = uVar4;
      LOCK();
      psVar1 = &pmVar20->mu;
      sVar15 = (psVar1->mu).state;
      (psVar1->mu).state = (psVar1->mu).state + -1;
      UNLOCK();
      sVar15 = sVar15 + -1;
      if (sVar15 != 0) {
        internal_sync___Mutex__unlockSlow(m,sVar15);
        uVar11 = local_c0;
        pauVar12 = generations_ptr;
        ppmVar18 = local_20;
        uVar13 = local_d0;
        puVar9 = local_18;
      }
      uVar19 = local_160 + 1;
    }
    if (p->batch == (func________uint8__error_ **)0x0) {
      _Var6.len = (int)in_stack_fffffffffffffe58;
      _Var6.array = (uint8 *)in_stack_fffffffffffffe50;
      _Var6.cap = (int)in_stack_fffffffffffffe60;
      eVar8.data = in_stack_fffffffffffffe70;
      eVar8.tab = in_stack_fffffffffffffe68;
      (**p->read)(_Var6,(int)puVar9,eVar8);
      if ((int)extraout_RAX_05 < 1) {
        uVar13 = 0;
        p_Var10 = (__uint8 *)0x0;
      }
      else {
        if ((uint)buffer_len < extraout_RAX_05) {
LAB_006d542a:
          runtime_panicBounds();
LAB_006d542f:
          runtime_panicBounds();
          goto LAB_006d5434;
        }
        local_68.len = extraout_RAX_05;
        local_68.cap = buffer_len;
        local_68.array = local_18;
        uVar13 = 1;
        p_Var10 = &local_68;
      }
      err_data = extraout_RCX_00;
      uVar14 = extraout_RBX_00;
      uVar11 = uVar13;
    }
    else {
      _Var5.len = (int)in_stack_fffffffffffffe58;
      _Var5.array = (__uint8 *)in_stack_fffffffffffffe50;
      _Var5.cap = (int)in_stack_fffffffffffffe60;
      eVar7.data = in_stack_fffffffffffffe70;
      eVar7.tab = in_stack_fffffffffffffe68;
      (**p->batch)(_Var5,eVar7);
      uVar13 = extraout_RBX;
      err_data = extraout_RSI_00;
      uVar14 = extraout_RDI_01;
      p_Var10 = extraout_RAX_04;
      uVar11 = extraout_RCX;
    }
    packets_ptr = p_Var10;
    uVar19 = 0;
    packets_len = uVar13;
    packets_cap = uVar11;
    err_itab = uVar14;
LAB_006d4e48:
    if ((int)uVar19 < (int)uVar13) {
                    /* Unresolved local var: []uint8 packet@[???] */
      uVar23 = uVar19 + 0x20;
      uVar21 = uVar23;
      if ((int)uVar13 < (int)uVar23) {
        uVar21 = uVar13;
      }
      if (uVar21 <= uVar11) {
        if (uVar19 <= uVar21) {
          local_d0 = uVar23;
          p_Var17 = (____uint8 *)(p_Var10 + uVar19);
          iVar22 = uVar21 - uVar19;
          while (0 < iVar22) {
            if ((p->children).len == 0) goto LAB_006d5416;
            local_d8 = iVar22;
            local_28 = p_Var17;
            packet_ptr = (uint8 *)p_Var17->array;
            packet_len = p_Var17->len;
            packet_cap = p_Var17->cap;
            packet.len = (int)in_stack_fffffffffffffe58;
            packet.array = (uint8 *)in_stack_fffffffffffffe50;
            packet.cap = (int)in_stack_fffffffffffffe60;
            main___Policy__Permits((*(p->children).array)->outbound,packet,SUB81(p_Var17->array,0));
            if (extraout_AL != '\0') {
              packet_00.len = (int)in_stack_fffffffffffffe58;
              packet_00.array = (uint8 *)in_stack_fffffffffffffe50;
              packet_00.cap = (int)in_stack_fffffffffffffe60;
              ~r1.len = (int)in_stack_fffffffffffffe70;
              ~r1.str = (uint8 *)in_stack_fffffffffffffe68;
              main_poolFlow(packet_00,(int)packet_ptr,packet_len,~r1);
              if (local_c8 <= extraout_RAX_06) goto LAB_006d5411;
              iVar22 = extraout_RAX_06 * 3;
              uVar13 = groups_ptr[extraout_RAX_06].len + 1;
              p_Var10 = groups_ptr[extraout_RAX_06].array;
              if ((uint)groups_ptr[extraout_RAX_06].cap < uVar13) {
                ~r0.len = (int)in_stack_fffffffffffffe58;
                ~r0.array = in_stack_fffffffffffffe50;
                ~r0.cap = (int)in_stack_fffffffffffffe60;
                local_e0 = iVar22;
                runtime_growslice(p_Var10,uVar13,groups_ptr[extraout_RAX_06].cap,1,
                                  (internal_abi_Type *)&DAT_00a63b58,~r0);
                iVar22 = local_e0;
                (&groups_ptr->cap)[local_e0] = extraout_RCX_01;
                p_Var10 = extraout_RAX_07;
                uVar13 = extraout_RBX_01;
                p_Var17 = groups_ptr;
                if (runtime_writeBarrier._0_4_ != 0) {
                  runtime_gcWriteBarrier2();
                  *extraout_R11_00 = extraout_RAX_08;
                  extraout_R11_00[1] = extraout_RSI_01;
                  p_Var10 = extraout_RAX_08;
                  uVar13 = extraout_RBX_02;
                  p_Var17 = extraout_R8_00;
                }
                (&p_Var17->array)[iVar22] = p_Var10;
              }
              (&groups_ptr->len)[iVar22] = uVar13;
              iVar22 = uVar13 * 3;
              p_Var10[uVar13 - 1].len = packet_len;
              p_Var10[uVar13 - 1].cap = packet_cap;
              if (runtime_writeBarrier._0_4_ != 0) {
                runtime_gcWriteBarrier2();
                *extraout_R11_01 = packet_ptr;
                extraout_R11_01[1] = extraout_R8_01;
                p_Var10 = extraout_RAX_09;
                iVar22 = extraout_RSI_02;
              }
              (&p_Var10[-1].array)[iVar22] = packet_ptr;
            }
            p_Var17 = local_28 + 1;
                    /* Unresolved local var: int slot@[???] */
            uVar13 = packets_len;
            uVar14 = err_itab;
            p_Var10 = packets_ptr;
            uVar11 = packets_cap;
            iVar22 = local_d8 + -1;
          }
          uVar23 = 0;
          p_Var17 = groups_ptr;
          uVar19 = local_d0;
          uVar21 = local_c8;
LAB_006d5080:
          if ((int)uVar23 < (int)uVar21) {
            if (p_Var17->len == 0) break;
            if (uVar23 < (uint)(p->children).len) {
              if (uVar23 < local_c0) {
                group_ptr = p_Var17->array;
                group_cap = p_Var17->cap;
                local_d8 = uVar23 * 3;
                p_Var3 = (____uint8 *)(generations_ptr + uVar23);
                in_stack_fffffffffffffe50 = (internal_abi_ITab *)p_Var3->array;
                in_stack_fffffffffffffe58 = (void *)p_Var3->len;
                in_stack_fffffffffffffe60 = (internal_abi_ITab *)p_Var3->cap;
                generation[1] = (uint64)in_stack_fffffffffffffe70;
                generation[0] = (uint64)in_stack_fffffffffffffe68;
                generation[2] = in_stack_fffffffffffffe78;
                local_168 = uVar23;
                group_len = p_Var17->len;
                local_110 = in_stack_fffffffffffffe50;
                pvStack_108 = in_stack_fffffffffffffe58;
                piStack_100 = in_stack_fffffffffffffe60;
                local_28 = p_Var17;
                main___Router__admitReadBatch
                          ((p->children).array[uVar23],*p_Var3,generation,SUB81(group_ptr,0));
                runtime_memclrHasPointers(group_ptr,group_len * 0x18);
                iVar22 = local_d8;
                (&groups_ptr->len)[local_d8] = 0;
                (&groups_ptr->cap)[local_d8] = group_cap;
                p_Var17 = groups_ptr;
                if (runtime_writeBarrier._0_4_ != 0) {
                  runtime_gcWriteBarrier2();
                  *extraout_R11_02 = group_ptr;
                  extraout_R11_02[1] = extraout_R8_02;
                  p_Var17 = extraout_RSI_03;
                }
                (&p_Var17->array)[iVar22] = group_ptr;
                uVar13 = packets_len;
                uVar14 = err_itab;
                p_Var10 = packets_ptr;
                uVar11 = packets_cap;
                p_Var17 = local_28;
                uVar19 = local_d0;
                uVar23 = local_168;
                uVar21 = local_c8;
                break;
              }
              runtime_panicBounds();
            }
            runtime_panicBounds();
LAB_006d5411:
            runtime_panicBounds();
LAB_006d5416:
            runtime_panicBounds();
            goto LAB_006d541b;
          }
          goto LAB_006d4e48;
        }
LAB_006d541b:
        runtime_panicBounds();
      }
      runtime_panicBounds();
      goto LAB_006d542a;
    }
    err.data = in_stack_fffffffffffffe58;
    err.tab = in_stack_fffffffffffffe50;
    target.data = in_stack_fffffffffffffe68;
    target.tab = in_stack_fffffffffffffe60;
    errors_Is(err,target,SUB81(uVar14,0));
    if (extraout_AL_00 == '\0') {
      if (err_itab != 0) {
        goto LAB_006d528d;
      }
      if (packets_len == 0) {
        err_data = io_EOF.data;
        err_itab = (uintptr)io_EOF.tab;
LAB_006d528d:
        local_20 = (p->children).array;
        local_c0 = (p->children).len;
        uVar13 = 0;
        while ((int)uVar13 < (int)local_c0) {
          local_b8 = local_20[uVar13];
          local_98 = &(local_b8->mu).mu;
          LOCK();
          bVar24 = (local_b8->mu).mu.state == 0;
          if (bVar24) {
            (local_b8->mu).mu.state = 1;
          }
          UNLOCK();
          local_c8 = uVar13;
          if (!bVar24) {
            internal_sync___Mutex__lockSlow(local_98);
                    /* Unresolved local var: int32 new@[???] */
          }
          pmVar20 = local_b8;
          puVar9 = err_data;
          if (local_b8->closed == false) {
            (local_b8->collectorError).tab = (internal_abi_ITab *)err_itab;
            if (runtime_writeBarrier._0_4_ != 0) {
              runtime_gcWriteBarrier2();
              *extraout_R11_03 = extraout_RCX_02;
              extraout_R11_03[1] = extraout_RAX_10;
              puVar9 = extraout_RCX_02;
            }
            (pmVar20->collectorError).data = puVar9;
          }
          runtime_selectnbsend((runtime_hchan *)pmVar20->notify[0],&local_168,SUB81(puVar9,0));
          LOCK();
          psVar1 = &local_b8->mu;
          sVar15 = (psVar1->mu).state;
          (psVar1->mu).state = (psVar1->mu).state + -1;
          UNLOCK();
          sVar15 = sVar15 + -1;
          if (sVar15 != 0) {
            internal_sync___Mutex__unlockSlow(local_98,sVar15);
          }
          uVar13 = local_c8 + 1;
        }
        (**local_10)();
        return;
      }
    }
    else {
      runtime_mcall();
    }
  } while( true );
  p_Var17 = p_Var17 + 1;
  uVar23 = uVar23 + 1;
  goto LAB_006d5080;
}

